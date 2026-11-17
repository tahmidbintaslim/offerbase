// Package contacts stores the people the candidate is in touch with, optionally linked to a job.
package contacts

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/apperr"
	"github.com/offerbase/offerbase/internal/jobs"
	"github.com/offerbase/offerbase/internal/validate"
)

type Contact struct {
	ID            string    `json:"id"`
	JobID         *string   `json:"job_id"`
	Name          string    `json:"name"`
	Company       string    `json:"company"`
	Role          string    `json:"role"`
	Email         string    `json:"email"`
	Link          string    `json:"link"`
	Notes         string    `json:"notes"`
	LastContacted *string   `json:"last_contacted"` // YYYY-MM-DD
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Patch fields that were not sent are unchanged. Null clears job_id and last_contacted; it is invalid for the others.
type Patch struct {
	JobID         jobs.Optional[string] `json:"job_id"`
	Name          jobs.Optional[string] `json:"name"`
	Company       jobs.Optional[string] `json:"company"`
	Role          jobs.Optional[string] `json:"role"`
	Email         jobs.Optional[string] `json:"email"`
	Link          jobs.Optional[string] `json:"link"`
	Notes         jobs.Optional[string] `json:"notes"`
	LastContacted jobs.Optional[string] `json:"last_contacted"`
}

type Service struct {
	Pool *pgxpool.Pool
	Jobs *jobs.Service
}

const cols = `id, job_id, name, company, role, email, link, notes, to_char(last_contacted, 'YYYY-MM-DD'), created_at, updated_at`

func scan(row pgx.Row) (Contact, error) {
	var c Contact
	err := row.Scan(&c.ID, &c.JobID, &c.Name, &c.Company, &c.Role, &c.Email, &c.Link, &c.Notes, &c.LastContacted,
		&c.CreatedAt, &c.UpdatedAt)
	return c, err
}

// check trims and validates the user-editable fields of c, and makes sure a linked job belongs to the owner.
func (s *Service) check(ctx context.Context, ownerID string, c *Contact) error {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" || utf8.RuneCountInString(c.Name) > 200 {
		return apperr.Invalid("name is required (max 200 characters)")
	}
	if utf8.RuneCountInString(c.Company) > 200 || utf8.RuneCountInString(c.Role) > 200 {
		return apperr.Invalid("company and role must be at most 200 characters")
	}
	if c.Email != "" {
		if a, err := mail.ParseAddress(c.Email); err != nil || a.Address != c.Email || len(c.Email) > 320 {
			return apperr.Invalid("email must be an email address")
		}
	}
	if c.Link != "" && (!validate.HTTPURL(c.Link) || len(c.Link) > 2048) {
		return apperr.Invalid("link must be an http(s) URL")
	}
	if utf8.RuneCountInString(c.Notes) > 10000 {
		return apperr.Invalid("notes must be at most 10000 characters")
	}
	if c.LastContacted != nil {
		// Postgres has no year 0000.
		if d, err := time.Parse(time.DateOnly, *c.LastContacted); err != nil || d.Year() < 1 {
			return apperr.Invalid("last_contacted must be a date formatted YYYY-MM-DD")
		}
	}
	if c.JobID != nil {
		// Through the jobs service, so another owner's job (or a malformed id) is never attachable.
		if _, err := s.Jobs.Get(ctx, ownerID, *c.JobID); errors.Is(err, apperr.ErrNotFound) {
			return apperr.Invalid("unknown job")
		} else if err != nil {
			return fmt.Errorf("check job %s: %w", *c.JobID, err)
		}
	}
	return nil
}

// List returns the owner's contacts, newest first; a non-empty jobID keeps only contacts linked to that job.
func (s *Service) List(ctx context.Context, ownerID, jobID string) ([]Contact, error) {
	var job *string
	if jobID != "" {
		if !validate.UUID(jobID) {
			return nil, apperr.Invalid("job_id must be a UUID")
		}
		job = &jobID
	}
	rows, err := s.Pool.Query(ctx, "select "+cols+` from contacts where owner_id=$1 and ($2::uuid is null or job_id=$2)
		order by created_at desc`, ownerID, job)
	if err != nil {
		return nil, fmt.Errorf("list contacts: %w", err)
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Contact, error) { return scan(r) })
	if err != nil {
		return nil, fmt.Errorf("list contacts: %w", err)
	}
	if list == nil {
		list = []Contact{}
	}
	return list, nil
}

func (s *Service) Get(ctx context.Context, ownerID, id string) (Contact, error) {
	if !validate.UUID(id) {
		return Contact{}, apperr.ErrNotFound
	}
	c, err := scan(s.Pool.QueryRow(ctx, "select "+cols+" from contacts where owner_id=$1 and id=$2", ownerID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Contact{}, apperr.ErrNotFound
	}
	return c, err
}

func (s *Service) Create(ctx context.Context, ownerID string, in Contact) (Contact, error) {
	if err := s.check(ctx, ownerID, &in); err != nil {
		return Contact{}, err
	}
	c, err := scan(s.Pool.QueryRow(ctx, `insert into contacts(owner_id, job_id, name, company, role, email, link, notes, last_contacted)
		values($1,$2,$3,$4,$5,$6,$7,$8,$9) returning `+cols,
		ownerID, in.JobID, in.Name, in.Company, in.Role, in.Email, in.Link, in.Notes, in.LastContacted))
	if err != nil {
		return Contact{}, fmt.Errorf("create contact: %w", err)
	}
	return c, nil
}

// set applies a sent, non-null patch field; null is rejected because these columns are not nullable.
func set(dst *string, o jobs.Optional[string], name string) error {
	if !o.Set {
		return nil
	}
	if o.Val == nil {
		return apperr.Invalid(name + " must not be null")
	}
	*dst = *o.Val
	return nil
}

func (s *Service) Update(ctx context.Context, ownerID, id string, p Patch) (Contact, error) {
	if !validate.UUID(id) {
		return Contact{}, apperr.ErrNotFound
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return Contact{}, fmt.Errorf("update contact: %w", err)
	}
	defer tx.Rollback(ctx)
	c, err := scan(tx.QueryRow(ctx, "select "+cols+" from contacts where owner_id=$1 and id=$2 for update", ownerID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Contact{}, apperr.ErrNotFound
	}
	if err != nil {
		return Contact{}, fmt.Errorf("load contact %s: %w", id, err)
	}
	if err := errors.Join(set(&c.Name, p.Name, "name"), set(&c.Company, p.Company, "company"), set(&c.Role, p.Role, "role"),
		set(&c.Email, p.Email, "email"), set(&c.Link, p.Link, "link"), set(&c.Notes, p.Notes, "notes")); err != nil {
		return Contact{}, apperr.Invalid(err.Error())
	}
	if p.JobID.Set {
		c.JobID = p.JobID.Val
	}
	if p.LastContacted.Set {
		c.LastContacted = p.LastContacted.Val
	}
	if err := s.check(ctx, ownerID, &c); err != nil {
		return Contact{}, err
	}
	c, err = scan(tx.QueryRow(ctx, `update contacts set job_id=$3, name=$4, company=$5, role=$6, email=$7, link=$8, notes=$9,
			last_contacted=$10, updated_at=now()
		where owner_id=$1 and id=$2 returning `+cols, ownerID, id, c.JobID, c.Name, c.Company, c.Role, c.Email, c.Link,
		c.Notes, c.LastContacted))
	if err != nil {
		return Contact{}, fmt.Errorf("update contact %s: %w", id, err)
	}
	return c, tx.Commit(ctx)
}

func (s *Service) Delete(ctx context.Context, ownerID, id string) error {
	if !validate.UUID(id) {
		return apperr.ErrNotFound
	}
	tag, err := s.Pool.Exec(ctx, "delete from contacts where owner_id=$1 and id=$2", ownerID, id)
	if err != nil {
		return fmt.Errorf("delete contact: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.ErrNotFound
	}
	return nil
}
