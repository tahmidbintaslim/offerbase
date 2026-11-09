// Package evidence stores the candidate's verified career facts that AI output may cite.
package evidence

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/apperr"
	"github.com/offerbase/offerbase/internal/validate"
)

var Kinds = []string{"role", "achievement", "project", "skill", "education", "story"}

type Item struct {
	ID        string         `json:"id"`
	ParentID  *string        `json:"parent_id"`
	Kind      string         `json:"kind"`
	Title     string         `json:"title"`
	Body      string         `json:"body"`
	Details   map[string]any `json:"details"`
	Source    string         `json:"source"`
	Verified  bool           `json:"verified"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type Filter struct {
	Kind         string
	Query        string
	VerifiedOnly bool
}

// Patch fields left nil are unchanged.
// shortcut: parent_id can be set but not cleared via PATCH, add explicit null handling when the UI needs it.
type Patch struct {
	Title    *string         `json:"title"`
	Body     *string         `json:"body"`
	Details  *map[string]any `json:"details"`
	Verified *bool           `json:"verified"`
	ParentID *string         `json:"parent_id"`
}

type Service struct{ Pool *pgxpool.Pool }

const cols = "id, parent_id, kind, title, body, details, source, verified, created_at, updated_at"

func scan(row pgx.Row) (Item, error) {
	var it Item
	err := row.Scan(&it.ID, &it.ParentID, &it.Kind, &it.Title, &it.Body, &it.Details, &it.Source, &it.Verified, &it.CreatedAt, &it.UpdatedAt)
	return it, err
}

func (s *Service) List(ctx context.Context, ownerID string, f Filter) ([]Item, error) {
	q := "select " + cols + " from evidence where owner_id=$1 and ($2='' or kind=$2) and (not $3 or verified)"
	args := []any{ownerID, f.Kind, f.VerifiedOnly}
	if f.Query != "" {
		q += " and search @@ websearch_to_tsquery('english', $4) order by ts_rank(search, websearch_to_tsquery('english', $4)) desc"
		args = append(args, f.Query)
	} else {
		q += " order by updated_at desc"
	}
	rows, err := s.Pool.Query(ctx, q+" limit 500", args...)
	if err != nil {
		return nil, fmt.Errorf("list evidence: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Item, error) { return scan(r) })
	if err != nil {
		return nil, fmt.Errorf("list evidence: %w", err)
	}
	if items == nil {
		items = []Item{}
	}
	return items, nil
}

func (s *Service) Get(ctx context.Context, ownerID, id string) (Item, error) {
	if !validate.UUID(id) {
		return Item{}, apperr.ErrNotFound
	}
	it, err := scan(s.Pool.QueryRow(ctx, "select "+cols+" from evidence where owner_id=$1 and id=$2", ownerID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Item{}, apperr.ErrNotFound
	}
	return it, err
}

func (s *Service) checkParent(ctx context.Context, ownerID string, parentID *string) error {
	if parentID == nil {
		return nil
	}
	if _, err := s.Get(ctx, ownerID, *parentID); err != nil {
		if errors.Is(err, apperr.ErrNotFound) {
			return apperr.Invalid("invalid parent_id")
		}
		return err
	}
	return nil
}

func validText(title, body string) error {
	if title == "" || len(title) > 200 {
		return apperr.Invalid("title must be 1 to 200 characters")
	}
	if len(body) > 10000 {
		return apperr.Invalid("body must be at most 10000 characters")
	}
	return nil
}

// Create stores a new item. Source defaults to manual; Verified is honoured so imports can be reviewed later.
func (s *Service) Create(ctx context.Context, ownerID string, in Item) (Item, error) {
	if !slices.Contains(Kinds, in.Kind) {
		return Item{}, apperr.Invalid("kind must be one of role, achievement, project, skill, education, story")
	}
	if in.Source == "" {
		in.Source = "manual"
	}
	if in.Source != "manual" && in.Source != "resume_import" && in.Source != "json_resume" {
		return Item{}, apperr.Invalid("invalid source")
	}
	if err := validText(in.Title, in.Body); err != nil {
		return Item{}, err
	}
	if err := s.checkParent(ctx, ownerID, in.ParentID); err != nil {
		return Item{}, err
	}
	if in.Details == nil {
		in.Details = map[string]any{}
	}
	return scan(s.Pool.QueryRow(ctx, `insert into evidence(owner_id, parent_id, kind, title, body, details, source, verified)
		values($1,$2,$3,$4,$5,$6,$7,$8) returning `+cols,
		ownerID, in.ParentID, in.Kind, in.Title, in.Body, in.Details, in.Source, in.Verified))
}

func (s *Service) Update(ctx context.Context, ownerID, id string, p Patch) (Item, error) {
	it, err := s.Get(ctx, ownerID, id)
	if err != nil {
		return Item{}, err
	}
	if p.Title != nil {
		it.Title = *p.Title
	}
	if p.Body != nil {
		it.Body = *p.Body
	}
	if p.Details != nil && *p.Details != nil {
		it.Details = *p.Details
	}
	if p.Verified != nil {
		it.Verified = *p.Verified
	}
	if p.ParentID != nil {
		if *p.ParentID == id {
			return Item{}, apperr.Invalid("invalid parent_id")
		}
		if err := s.checkParent(ctx, ownerID, p.ParentID); err != nil {
			return Item{}, err
		}
		it.ParentID = p.ParentID
	}
	if err := validText(it.Title, it.Body); err != nil {
		return Item{}, err
	}
	it, err = scan(s.Pool.QueryRow(ctx, `update evidence set title=$3, body=$4, details=$5, verified=$6, parent_id=$7, updated_at=now()
		where owner_id=$1 and id=$2 returning `+cols, ownerID, id, it.Title, it.Body, it.Details, it.Verified, it.ParentID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Item{}, apperr.ErrNotFound
	}
	return it, err
}

func (s *Service) Delete(ctx context.Context, ownerID, id string) error {
	if !validate.UUID(id) {
		return apperr.ErrNotFound
	}
	tag, err := s.Pool.Exec(ctx, "delete from evidence where owner_id=$1 and id=$2", ownerID, id)
	if err != nil {
		return fmt.Errorf("delete evidence: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.ErrNotFound
	}
	return nil
}
