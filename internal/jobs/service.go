// Package jobs stores job postings the candidate captured or is watching.
package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/apperr"
	"github.com/offerbase/offerbase/internal/lang"
	"github.com/offerbase/offerbase/internal/validate"
)

type Job struct {
	ID             string         `json:"id"`
	URL            string         `json:"url"`
	Company        string         `json:"company"`
	Title          string         `json:"title"`
	Location       string         `json:"location"`
	Description    string         `json:"description"`
	Source         string         `json:"source"`
	SalaryMin      *int           `json:"salary_min"`
	SalaryMax      *int           `json:"salary_max"`
	SalaryCurrency string         `json:"salary_currency"`
	Deadline       *string        `json:"deadline"` // YYYY-MM-DD
	Excitement     *int           `json:"excitement"`
	Notes          map[string]any `json:"notes"` // rich-text document from the editor; opaque here
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

// Optional is a PATCH field that tells an absent key (Set=false) from an explicit null (Set=true, Val=nil).
type Optional[T any] struct {
	Set bool
	Val *T
}

func (o *Optional[T]) UnmarshalJSON(b []byte) error {
	o.Set, o.Val = true, nil
	if string(b) == "null" {
		return nil
	}
	return json.Unmarshal(b, &o.Val)
}

// Patch fields that were not sent are unchanged. Null clears salary_min, salary_max, deadline
// and excitement; it is invalid for the other fields.
type Patch struct {
	URL            Optional[string]         `json:"url"`
	Company        Optional[string]         `json:"company"`
	Title          Optional[string]         `json:"title"`
	Location       Optional[string]         `json:"location"`
	Description    Optional[string]         `json:"description"`
	SalaryMin      Optional[int]            `json:"salary_min"`
	SalaryMax      Optional[int]            `json:"salary_max"`
	SalaryCurrency Optional[string]         `json:"salary_currency"`
	Deadline       Optional[string]         `json:"deadline"`
	Excitement     Optional[int]            `json:"excitement"`
	Notes          Optional[map[string]any] `json:"notes"`
}

const maxNotesBytes = 200 * 1024

type Service struct{ Pool *pgxpool.Pool }

const cols = `id, url, company, title, location, description, source, salary_min, salary_max, salary_currency,
	to_char(deadline, 'YYYY-MM-DD'), excitement, notes, created_at, updated_at`

func scan(row pgx.Row) (Job, error) {
	var j Job
	err := row.Scan(&j.ID, &j.URL, &j.Company, &j.Title, &j.Location, &j.Description, &j.Source, &j.SalaryMin, &j.SalaryMax,
		&j.SalaryCurrency, &j.Deadline, &j.Excitement, &j.Notes, &j.CreatedAt, &j.UpdatedAt)
	return j, err
}

func english(j Job) error {
	if !lang.IsEnglish(j.Title + "\n" + j.Description) {
		return apperr.New(apperr.KindUnprocessable, lang.Message)
	}
	return nil
}

// check validates the user-editable fields of j and defaults nil notes to an empty document.
func check(j *Job) error {
	if j.URL != "" && !validate.HTTPURL(j.URL) {
		return apperr.Invalid("url must be an http(s) URL")
	}
	if j.Company == "" || len(j.Company) > 200 || j.Title == "" || len(j.Title) > 200 || len(j.Location) > 200 {
		return apperr.Invalid("company and title are required (max 200 characters)")
	}
	if len(j.Description) > 100000 {
		return apperr.Invalid("description must be at most 100000 characters")
	}
	for _, v := range []*int{j.SalaryMin, j.SalaryMax} {
		if v != nil && (*v < 0 || *v > math.MaxInt32) {
			return apperr.Invalid("salary_min and salary_max must be between 0 and 2147483647")
		}
	}
	if j.SalaryMin != nil && j.SalaryMax != nil && *j.SalaryMax < *j.SalaryMin {
		return apperr.Invalid("salary_max must not be less than salary_min")
	}
	if utf8.RuneCountInString(j.SalaryCurrency) > 3 {
		return apperr.Invalid("salary_currency must be at most 3 characters")
	}
	if j.Deadline != nil {
		// Postgres has no year 0000.
		if d, err := time.Parse(time.DateOnly, *j.Deadline); err != nil || d.Year() < 1 {
			return apperr.Invalid("deadline must be a date formatted YYYY-MM-DD")
		}
	}
	if j.Excitement != nil && (*j.Excitement < 1 || *j.Excitement > 5) {
		return apperr.Invalid("excitement must be between 1 and 5")
	}
	if j.Notes == nil {
		j.Notes = map[string]any{}
	}
	if b, err := json.Marshal(j.Notes); err != nil || len(b) > maxNotesBytes {
		return apperr.Invalid("notes must be a JSON object of at most 200 KB")
	}
	return nil
}

func (s *Service) List(ctx context.Context, ownerID string) ([]Job, error) {
	rows, err := s.Pool.Query(ctx, "select "+cols+" from jobs where owner_id=$1 order by created_at desc", ownerID)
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
	if err := check(&in); err != nil {
		return Job{}, false, err
	}
	if err := english(in); err != nil {
		return Job{}, false, err
	}
	if in.Source == "" {
		in.Source = "manual"
	}
	if in.Source != "manual" && in.Source != "extension" && in.Source != "ats" {
		return Job{}, false, apperr.Invalid("source must be manual, extension or ats")
	}
	j, err := scan(s.Pool.QueryRow(ctx, `insert into jobs(owner_id, url, company, title, location, description, source,
			salary_min, salary_max, salary_currency, deadline, excitement, notes)
		values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) on conflict (owner_id, url) where url <> '' do nothing returning `+cols,
		ownerID, in.URL, in.Company, in.Title, in.Location, in.Description, in.Source,
		in.SalaryMin, in.SalaryMax, in.SalaryCurrency, in.Deadline, in.Excitement, in.Notes))
	if errors.Is(err, pgx.ErrNoRows) {
		j, err = scan(s.Pool.QueryRow(ctx, "select "+cols+" from jobs where owner_id=$1 and url=$2", ownerID, in.URL))
		return j, false, err
	}
	if err != nil {
		return Job{}, false, fmt.Errorf("capture job: %w", err)
	}
	return j, true, nil
}

// set applies a sent, non-null patch field; null is rejected because these columns are not nullable.
func set[T any](dst *T, o Optional[T], name string) error {
	if !o.Set {
		return nil
	}
	if o.Val == nil {
		return apperr.Invalid(name + " must not be null")
	}
	*dst = *o.Val
	return nil
}

// Update applies p to the owner's job. A url already used by another of the owner's jobs is a conflict.
func (s *Service) Update(ctx context.Context, ownerID, id string, p Patch) (Job, error) {
	if !validate.UUID(id) {
		return Job{}, apperr.ErrNotFound
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return Job{}, fmt.Errorf("update job: %w", err)
	}
	defer tx.Rollback(ctx)
	j, err := scan(tx.QueryRow(ctx, "select "+cols+" from jobs where owner_id=$1 and id=$2 for update", ownerID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Job{}, apperr.ErrNotFound
	}
	if err != nil {
		return Job{}, fmt.Errorf("load job %s: %w", id, err)
	}
	if err := errors.Join(set(&j.URL, p.URL, "url"), set(&j.Company, p.Company, "company"), set(&j.Title, p.Title, "title"),
		set(&j.Location, p.Location, "location"), set(&j.Description, p.Description, "description"),
		set(&j.SalaryCurrency, p.SalaryCurrency, "salary_currency"), set(&j.Notes, p.Notes, "notes")); err != nil {
		return Job{}, apperr.Invalid(err.Error())
	}
	if p.SalaryMin.Set {
		j.SalaryMin = p.SalaryMin.Val
	}
	if p.SalaryMax.Set {
		j.SalaryMax = p.SalaryMax.Val
	}
	if p.Deadline.Set {
		j.Deadline = p.Deadline.Val
	}
	if p.Excitement.Set {
		j.Excitement = p.Excitement.Val
	}
	if err := check(&j); err != nil {
		return Job{}, err
	}
	// Only re-check language when the text changes, so notes/details edits work on jobs saved before the rule.
	if p.Title.Set || p.Description.Set {
		if err := english(j); err != nil {
			return Job{}, err
		}
	}
	j, err = scan(tx.QueryRow(ctx, `update jobs set url=$3, company=$4, title=$5, location=$6, description=$7, salary_min=$8,
			salary_max=$9, salary_currency=$10, deadline=$11, excitement=$12, notes=$13, updated_at=now()
		where owner_id=$1 and id=$2 returning `+cols, ownerID, id, j.URL, j.Company, j.Title, j.Location, j.Description,
		j.SalaryMin, j.SalaryMax, j.SalaryCurrency, j.Deadline, j.Excitement, j.Notes))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Job{}, apperr.New(apperr.KindConflict, "another job already uses this url")
	}
	if err != nil {
		return Job{}, fmt.Errorf("update job %s: %w", id, err)
	}
	return j, tx.Commit(ctx)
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
