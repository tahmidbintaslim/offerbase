// Package auth implements local accounts and cookie sessions.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/apperr"
)

const sessionTTL = 30 * 24 * time.Hour

type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type Service struct {
	Pool        *pgxpool.Pool
	AllowSignup bool
	limiter     limiter
}

var errBadLogin = apperr.New(apperr.KindUnauthorized, "invalid email or password")

// dummyHash keeps login timing similar for unknown emails.
var dummyHash, _ = HashPassword("offerbase-timing-equalizer")

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// validEmail is a shape check, not deliverability: x@y, ≤254 bytes, no whitespace or NUL.
func validEmail(email string) bool {
	at := strings.IndexByte(email, '@')
	return at >= 1 && at < len(email)-1 && len(email) <= 254 && !strings.ContainsAny(email, " \t\r\n\x00")
}

func (s *Service) Signup(ctx context.Context, email, pw string) (User, error) {
	email = normalizeEmail(email)
	if !validEmail(email) {
		return User{}, apperr.Invalid("invalid email address")
	}
	if len(pw) < 12 || len(pw) > 1024 {
		return User{}, apperr.Invalid("password must be 12 to 1024 characters")
	}
	if !s.AllowSignup {
		var exists bool
		if err := s.Pool.QueryRow(ctx, "select exists(select 1 from users)").Scan(&exists); err != nil {
			return User{}, fmt.Errorf("count users: %w", err)
		}
		if exists {
			return User{}, apperr.New(apperr.KindForbidden, "signup is disabled")
		}
	}
	hash, err := HashPassword(pw)
	if err != nil {
		return User{}, err
	}
	var u User
	err = s.Pool.QueryRow(ctx, `insert into users(email, password_hash) values($1,$2)
		on conflict (email) do nothing returning id, email, created_at`, email, hash).Scan(&u.ID, &u.Email, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, apperr.New(apperr.KindConflict, "email already registered")
	}
	if err != nil {
		return User{}, fmt.Errorf("insert user: %w", err)
	}
	return u, nil
}

// Login verifies credentials and returns a new session token.
func (s *Service) Login(ctx context.Context, email, pw string) (string, User, error) {
	email = normalizeEmail(email)
	if !validEmail(email) {
		return "", User{}, errBadLogin
	}
	if !s.limiter.attempt(email) {
		return "", User{}, apperr.New(apperr.KindRateLimited, "too many failed attempts; try again later")
	}
	var u User
	var hash *string // nil for Clerk-only accounts
	err := s.Pool.QueryRow(ctx, "select id, email, created_at, password_hash from users where email=$1", email).
		Scan(&u.ID, &u.Email, &u.CreatedAt, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		CheckPassword(dummyHash, pw)
		return "", User{}, errBadLogin
	}
	if err != nil {
		return "", User{}, fmt.Errorf("load user: %w", err)
	}
	if hash == nil {
		CheckPassword(dummyHash, pw)
		return "", User{}, errBadLogin
	}
	ok, err := CheckPassword(*hash, pw)
	if err != nil {
		return "", User{}, err
	}
	if !ok {
		return "", User{}, errBadLogin
	}
	s.limiter.reset(email)
	token, err := s.newSession(ctx, u.ID)
	return token, u, err
}

func (s *Service) newSession(ctx context.Context, userID string) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	if _, err := s.Pool.Exec(ctx, "insert into sessions(token_hash, user_id, expires_at) values($1,$2,$3)",
		hashToken(token), userID, time.Now().Add(sessionTTL)); err != nil {
		return "", fmt.Errorf("insert session: %w", err)
	}
	return token, nil
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func (s *Service) Logout(ctx context.Context, token string) error {
	_, err := s.Pool.Exec(ctx, "delete from sessions where token_hash=$1", hashToken(token))
	return err
}

// UserBySession returns the user for a valid, unexpired session token.
// shortcut: expired session rows are never purged, add a periodic delete when a job queue exists.
func (s *Service) UserBySession(ctx context.Context, token string) (User, error) {
	var u User
	err := s.Pool.QueryRow(ctx, `select u.id, u.email, u.created_at from sessions s join users u on u.id = s.user_id
		where s.token_hash=$1 and s.expires_at > now()`, hashToken(token)).Scan(&u.ID, &u.Email, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, apperr.ErrUnauthorized
	}
	return u, err
}

func (s *Service) UserByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := s.Pool.QueryRow(ctx, "select id, email, created_at from users where email=$1", normalizeEmail(email)).
		Scan(&u.ID, &u.Email, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, apperr.ErrNotFound
	}
	return u, err
}

// DeleteUser removes the user; every owned row is removed by ON DELETE CASCADE.
func (s *Service) DeleteUser(ctx context.Context, id string) error {
	_, err := s.Pool.Exec(ctx, "delete from users where id=$1", id)
	return err
}

// UserByClerk returns the local user for a Clerk subject, creating it on first sign-in.
// An email already owned by a local password account is refused, never silently linked.
func (s *Service) UserByClerk(ctx context.Context, clerkID, email string) (User, error) {
	email = normalizeEmail(email)
	u, err := s.byClerk(ctx, clerkID)
	if err == nil {
		// Keep the email in step with Clerk; skip if another account already owns the new address.
		if validEmail(email) && email != u.Email {
			if _, err := s.Pool.Exec(ctx, `update users set email=$2 where id=$1
				and not exists (select 1 from users where email=$2)`, u.ID, email); err != nil {
				return User{}, fmt.Errorf("sync clerk email: %w", err)
			}
			return s.byClerk(ctx, clerkID)
		}
		return u, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return User{}, err
	}
	if !validEmail(email) {
		return User{}, apperr.New(apperr.KindUnauthorized, "session token has no email claim")
	}
	err = s.Pool.QueryRow(ctx, `insert into users(email, clerk_id) values($1,$2)
		on conflict do nothing returning id, email, created_at`, email, clerkID).Scan(&u.ID, &u.Email, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		// Either a concurrent first request for this Clerk user won the insert, or the email belongs to another account.
		if u, err := s.byClerk(ctx, clerkID); err == nil {
			return u, nil
		}
		return User{}, apperr.New(apperr.KindConflict, "this email already has an Offerbase account")
	}
	if err != nil {
		return User{}, fmt.Errorf("provision clerk user: %w", err)
	}
	return u, nil
}

func (s *Service) byClerk(ctx context.Context, clerkID string) (User, error) {
	var u User
	err := s.Pool.QueryRow(ctx, "select id, email, created_at from users where clerk_id=$1", clerkID).Scan(&u.ID, &u.Email, &u.CreatedAt)
	return u, err
}
