// Package jobs stores job postings the candidate captured or is watching.
package jobs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/apperr"
	"github.com/offerbase/offerbase/internal/validate"
)

type Job struct {
	ID          string    `json:"id"`
	URL         string    `json:"url"`
	Company     string    `json:"company"`
	Title       string    `json:"title"`
	Location    string    `json:"location"`
	Description string    `json:"description"`
	Source      string    `json:"source"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Service struct{ Pool *pgxpool.Pool }

const cols = "id, url, company, title, location, description, source, created_at, updated_at"

func scan(row pgx.Row) (Job, error) {
	var j Job
	err := row.Scan(&j.ID, &j.URL, &j.Company, &j.Title, &j.Location, &j.Description, &j.Source, &j.CreatedAt, &j.UpdatedAt)
	return j, err
}

func (s *Service) List(ctx context.Context, ownerID string) ([]Job, error) {
	rows, err := s.Pool.Query(ctx, "select "+cols+" from jobs where owner_id=$1 order by created_at desc limit 1000", ownerID)
	if err != nil {
		return nil, fmt.Errorf("list jobs: %w", err)
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Job, error) { return scan(r) })
	if err != nil {
		return nil, fmt.Errorf("list jobs: %w", err)
	}
	if list == nil {
		list = []Job{}
	}
	return list, nil
}

func (s *Service) Get(ctx context.Context, ownerID, id string) (Job, error) {
	if !validate.UUID(id) {
		return Job{}, apperr.ErrNotFound
	}
	j, err := scan(s.Pool.QueryRow(ctx, "select "+cols+" from jobs where owner_id=$1 and id=$2", ownerID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Job{}, apperr.ErrNotFound
	}
	return j, err
}

// Capture saves a job. A URL already captured by this owner returns the existing job with created=false.
func (s *Service) Capture(ctx context.Context, ownerID string, in Job) (Job, bool, error) {
	if in.URL != "" && !validate.HTTPURL(in.URL) {
		return Job{}, false, apperr.Invalid("url must be an http(s) URL")
	}
	if in.Company == "" || len(in.Company) > 200 || in.Title == "" || len(in.Title) > 200 || len(in.Location) > 200 {
		return Job{}, false, apperr.Invalid("company and title are required (max 200 characters)")
	}
	if len(in.Description) > 100000 {
		return Job{}, false, apperr.Invalid("description must be at most 100000 characters")
	}
	if in.Source == "" {
		in.Source = "manual"
	}
	if in.Source != "manual" && in.Source != "extension" && in.Source != "ats" {
		return Job{}, false, apperr.Invalid("source must be manual, extension or ats")
	}
	j, err := scan(s.Pool.QueryRow(ctx, `insert into jobs(owner_id, url, company, title, location, description, source)
		values($1,$2,$3,$4,$5,$6,$7) on conflict (owner_id, url) where url <> '' do nothing returning `+cols,
		ownerID, in.URL, in.Company, in.Title, in.Location, in.Description, in.Source))
	if errors.Is(err, pgx.ErrNoRows) {
		j, err = scan(s.Pool.QueryRow(ctx, "select "+cols+" from jobs where owner_id=$1 and url=$2", ownerID, in.URL))
		return j, false, err
	}
	if err != nil {
		return Job{}, false, fmt.Errorf("capture job: %w", err)
	}
	return j, true, nil
}

func (s *Service) Delete(ctx context.Context, ownerID, id string) error {
	if !validate.UUID(id) {
		return apperr.ErrNotFound
	}
	tag, err := s.Pool.Exec(ctx, "delete from jobs where owner_id=$1 and id=$2", ownerID, id)
	if err != nil {
		return fmt.Errorf("delete job: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.ErrNotFound
	}
	return nil
}
