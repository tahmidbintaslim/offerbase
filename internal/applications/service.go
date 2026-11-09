// Package applications tracks the candidate's applications and their status history.
package applications

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/apperr"
	"github.com/offerbase/offerbase/internal/jobs"
	"github.com/offerbase/offerbase/internal/validate"
)

var Statuses = []string{"saved", "applied", "interviewing", "offer", "rejected", "withdrawn"}

type Event struct {
	FromStatus *string   `json:"from_status"`
	ToStatus   string    `json:"to_status"`
	At         time.Time `json:"at"`
}

type Application struct {
	ID        string     `json:"id"`
	JobID     string     `json:"job_id"`
	Status    string     `json:"status"`
	Notes     string     `json:"notes"`
	AppliedAt *time.Time `json:"applied_at"`
	Events    []Event    `json:"events,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// Patch fields left nil are unchanged.
type Patch struct {
	Status    *string    `json:"status"`
	Notes     *string    `json:"notes"`
	AppliedAt *time.Time `json:"applied_at"`
}

type Service struct {
	Pool *pgxpool.Pool
	Jobs *jobs.Service
}

const cols = "id, job_id, status, notes, applied_at, created_at, updated_at"

func scan(row pgx.Row) (Application, error) {
	var a Application
	err := row.Scan(&a.ID, &a.JobID, &a.Status, &a.Notes, &a.AppliedAt, &a.CreatedAt, &a.UpdatedAt)
	return a, err
}

func validStatus(s string) error {
	if !slices.Contains(Statuses, s) {
		return apperr.Invalid("status must be one of saved, applied, interviewing, offer, rejected, withdrawn")
	}
	return nil
}

func (s *Service) List(ctx context.Context, ownerID, status string) ([]Application, error) {
	if status != "" {
		if err := validStatus(status); err != nil {
			return nil, err
		}
	}
	rows, err := s.Pool.Query(ctx, "select "+cols+` from applications where owner_id=$1 and ($2='' or status=$2)
		order by updated_at desc limit 1000`, ownerID, status)
	if err != nil {
		return nil, fmt.Errorf("list applications: %w", err)
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Application, error) { return scan(r) })
	if err != nil {
		return nil, fmt.Errorf("list applications: %w", err)
	}
	if list == nil {
		list = []Application{}
	}
	return list, nil
}

// Get returns the application with its events, oldest first.
func (s *Service) Get(ctx context.Context, ownerID, id string) (Application, error) {
	if !validate.UUID(id) {
		return Application{}, apperr.ErrNotFound
	}
	a, err := scan(s.Pool.QueryRow(ctx, "select "+cols+" from applications where owner_id=$1 and id=$2", ownerID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Application{}, apperr.ErrNotFound
	}
	if err != nil {
		return Application{}, fmt.Errorf("get application: %w", err)
	}
	rows, err := s.Pool.Query(ctx, `select from_status, to_status, at from application_events
		where owner_id=$1 and application_id=$2 order by at, id`, ownerID, id)
	if err != nil {
		return Application{}, fmt.Errorf("get events: %w", err)
	}
	a.Events, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Event])
	if err != nil {
		return Application{}, fmt.Errorf("get events: %w", err)
	}
	return a, nil
}

func (s *Service) Create(ctx context.Context, ownerID, jobID, status string) (Application, error) {
	if status == "" {
		status = "saved"
	}
	if err := validStatus(status); err != nil {
		return Application{}, err
	}
	if _, err := s.Jobs.Get(ctx, ownerID, jobID); err != nil {
		return Application{}, err
	}
	var appliedAt *time.Time
	if status != "saved" {
		now := time.Now()
		appliedAt = &now
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return Application{}, err
	}
	defer tx.Rollback(ctx)
	a, err := scan(tx.QueryRow(ctx, `insert into applications(owner_id, job_id, status, applied_at) values($1,$2,$3,$4)
		on conflict (owner_id, job_id) do nothing returning `+cols, ownerID, jobID, status, appliedAt))
	if errors.Is(err, pgx.ErrNoRows) {
		return Application{}, apperr.New(apperr.KindConflict, "an application for this job already exists")
	}
	if err != nil {
		return Application{}, fmt.Errorf("create application: %w", err)
	}
	if _, err := tx.Exec(ctx, "insert into application_events(owner_id, application_id, to_status) values($1,$2,$3)",
		ownerID, a.ID, status); err != nil {
		return Application{}, fmt.Errorf("create event: %w", err)
	}
	return a, tx.Commit(ctx)
}

// Update applies p; a status change records one event in the same transaction.
func (s *Service) Update(ctx context.Context, ownerID, id string, p Patch) (Application, error) {
	if !validate.UUID(id) {
		return Application{}, apperr.ErrNotFound
	}
	if p.Status != nil {
		if err := validStatus(*p.Status); err != nil {
			return Application{}, err
		}
	}
	if p.Notes != nil && len(*p.Notes) > 20000 {
		return Application{}, apperr.Invalid("notes must be at most 20000 characters")
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return Application{}, err
	}
	defer tx.Rollback(ctx)
	a, err := scan(tx.QueryRow(ctx, "select "+cols+" from applications where owner_id=$1 and id=$2 for update", ownerID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Application{}, apperr.ErrNotFound
	}
	if err != nil {
		return Application{}, fmt.Errorf("load application: %w", err)
	}
	from := a.Status
	if p.Notes != nil {
		a.Notes = *p.Notes
	}
	if p.AppliedAt != nil {
		a.AppliedAt = p.AppliedAt
	}
	if p.Status != nil {
		a.Status = *p.Status
		if a.Status == "applied" && a.AppliedAt == nil {
			now := time.Now()
			a.AppliedAt = &now
		}
	}
	a, err = scan(tx.QueryRow(ctx, `update applications set status=$3, notes=$4, applied_at=$5, updated_at=now()
		where owner_id=$1 and id=$2 returning `+cols, ownerID, id, a.Status, a.Notes, a.AppliedAt))
	if err != nil {
		return Application{}, fmt.Errorf("update application: %w", err)
	}
	if a.Status != from {
		if _, err := tx.Exec(ctx, `insert into application_events(owner_id, application_id, from_status, to_status)
			values($1,$2,$3,$4)`, ownerID, id, from, a.Status); err != nil {
			return Application{}, fmt.Errorf("record event: %w", err)
		}
	}
	return a, tx.Commit(ctx)
}
