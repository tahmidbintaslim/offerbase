// Package profile stores the candidate's headline profile (one row per user).
package profile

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

type Link struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type Profile struct {
	FullName  string    `json:"full_name"`
	Headline  string    `json:"headline"`
	Location  string    `json:"location"`
	Summary   string    `json:"summary"`
	Links     []Link    `json:"links"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Service struct{ Pool *pgxpool.Pool }

// Get returns the owner's profile, or an empty one if none was saved yet.
func (s *Service) Get(ctx context.Context, ownerID string) (Profile, error) {
	p := Profile{Links: []Link{}}
	err := s.Pool.QueryRow(ctx, `select full_name, headline, location, summary, links, updated_at
		from profiles where owner_id=$1`, ownerID).Scan(&p.FullName, &p.Headline, &p.Location, &p.Summary, &p.Links, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, nil
	}
	if err != nil {
		return Profile{}, fmt.Errorf("get profile: %w", err)
	}
	return p, nil
}

func (s *Service) Put(ctx context.Context, ownerID string, p Profile) (Profile, error) {
	if len(p.FullName) > 200 || len(p.Headline) > 200 || len(p.Location) > 200 || len(p.Summary) > 5000 {
		return Profile{}, apperr.Invalid("profile field too long")
	}
	if len(p.Links) > 20 {
		return Profile{}, apperr.Invalid("at most 20 links")
	}
	for _, l := range p.Links {
		if !validate.HTTPURL(l.URL) || len(l.Label) > 100 {
			return Profile{}, apperr.Invalid("links need a label under 100 characters and an http(s) URL")
		}
	}
	if p.Links == nil {
		p.Links = []Link{}
	}
	err := s.Pool.QueryRow(ctx, `insert into profiles(owner_id, full_name, headline, location, summary, links)
		values($1,$2,$3,$4,$5,$6)
		on conflict (owner_id) do update set full_name=excluded.full_name, headline=excluded.headline,
		  location=excluded.location, summary=excluded.summary, links=excluded.links, updated_at=now()
		returning updated_at`, ownerID, p.FullName, p.Headline, p.Location, p.Summary, p.Links).Scan(&p.UpdatedAt)
	if err != nil {
		return Profile{}, fmt.Errorf("put profile: %w", err)
	}
	return p, nil
}
