package auth

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/offerbase/offerbase/internal/apperr"
	"github.com/offerbase/offerbase/internal/httpx"
)

const cookieName = "ob_session"

type Handler struct {
	Svc           *Service
	SecureCookies bool
	// Clerk, when set, also accepts "Authorization: Bearer <Clerk session token>" (hosted mode).
	Clerk          *Clerk
	PublishableKey string
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Register(r *httpx.Router) {
	r.Handle("POST /api/auth/signup", http.HandlerFunc(h.signup))
	r.Handle("POST /api/auth/login", http.HandlerFunc(h.login))
	r.Handle("POST /api/auth/logout", http.HandlerFunc(h.logout))
	r.Handle("GET /api/me", h.Require(http.HandlerFunc(h.me)))
	r.Handle("GET /api/config", http.HandlerFunc(h.config))
}

// hostedOnly refuses local password endpoints when Clerk is configured, so nobody can create
// or use a password account on a hosted server.
func (h *Handler) hostedOnly(w http.ResponseWriter, r *http.Request) bool {
	if h.Clerk == nil {
		return false
	}
	httpx.Fail(w, r, apperr.New(apperr.KindForbidden, "Use the hosted sign-in"))
	return true
}

func (h *Handler) signup(w http.ResponseWriter, r *http.Request) {
	if h.hostedOnly(w, r) {
		return
	}
	var c credentials
	if err := httpx.Decode(w, r, &c); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	u, err := h.Svc.Signup(r.Context(), c.Email, c.Password)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, u)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	if h.hostedOnly(w, r) {
		return
	}
	var c credentials
	if err := httpx.Decode(w, r, &c); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	token, u, err := h.Svc.Login(r.Context(), c.Email, c.Password)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	h.setCookie(w, token, int(sessionTTL.Seconds()))
	httpx.JSON(w, http.StatusOK, u)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		if err := h.Svc.Logout(r.Context(), c.Value); err != nil {
			httpx.Fail(w, r, err)
			return
		}
	}
	h.ClearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, r.Context().Value(userKey{}).(User))
}

// config tells the web app which sign-in to show; the publishable key is public by design.
func (h *Handler) config(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, map[string]string{"clerk_publishable_key": h.PublishableKey})
}

func (h *Handler) setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: h.SecureCookies,
	})
}

// ClearCookie expires the session cookie in the browser.
func (h *Handler) ClearCookie(w http.ResponseWriter) { h.setCookie(w, "", -1) }

type userKey struct{}

// Require rejects requests without a valid session and stores the user id in the context.
func (h *Handler) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, err := h.authenticate(r)
		if err != nil {
			httpx.Fail(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
	})
}

func (h *Handler) authenticate(r *http.Request) (User, error) {
	if bearer, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok && h.Clerk != nil {
		cl, err := h.Clerk.Verify(r.Context(), bearer)
		if err != nil {
			slog.Info("clerk token rejected", "reason", err.Error())
			return User{}, apperr.ErrUnauthorized
		}
		return h.Svc.UserByClerk(r.Context(), cl.Sub, cl.Email)
	}
	c, err := r.Cookie(cookieName)
	if err != nil {
		return User{}, apperr.ErrUnauthorized
	}
	return h.Svc.UserBySession(r.Context(), c.Value)
}

// CurrentUser returns the authenticated user; zero value outside Require.
func CurrentUser(ctx context.Context) User {
	u, _ := ctx.Value(userKey{}).(User)
	return u
}

// UserID returns the authenticated user's id; empty outside Require.
func UserID(ctx context.Context) string {
	return CurrentUser(ctx).ID
}
