// Package account exports all of a user's data and deletes the account.
package account

import (
	"context"
	"time"

	"github.com/offerbase/offerbase/internal/applications"
	"github.com/offerbase/offerbase/internal/auth"
	"github.com/offerbase/offerbase/internal/contacts"
	"github.com/offerbase/offerbase/internal/evidence"
	"github.com/offerbase/offerbase/internal/jobs"
	"github.com/offerbase/offerbase/internal/profile"
	"github.com/offerbase/offerbase/internal/resumes"
	"github.com/offerbase/offerbase/internal/tailor"
)

type Export struct {
	ExportedAt   time.Time                  `json:"exported_at"`
	User         auth.User                  `json:"user"`
	Profile      profile.Profile            `json:"profile"`
	Evidence     []evidence.Item            `json:"evidence"`
	Jobs         []jobs.Job                 `json:"jobs"`
	Applications []applications.Application `json:"applications"`
	Contacts     []contacts.Contact         `json:"contacts"`
	Resumes      []resumes.Resume           `json:"resumes"`
	Tailored     []tailor.Tailored          `json:"tailored_resumes"`
}

type Service struct {
	Auth         *auth.Service
	Profile      *profile.Service
	Evidence     *evidence.Service
	Jobs         *jobs.Service
	Applications *applications.Service
	Contacts     *contacts.Service
	Resumes      *resumes.Service
	Tailored     *tailor.Service
}

// Export gathers every row the user owns. New tables must be added here (see security rules).
func (s *Service) Export(ctx context.Context, u auth.User) (Export, error) {
	ex := Export{ExportedAt: time.Now().UTC(), User: u}
	var err error
	if ex.Profile, err = s.Profile.Get(ctx, u.ID); err != nil {
		return Export{}, err
	}
	if ex.Evidence, err = s.Evidence.List(ctx, u.ID, evidence.Filter{}); err != nil {
		return Export{}, err
	}
	if ex.Jobs, err = s.Jobs.List(ctx, u.ID); err != nil {
		return Export{}, err
	}
	if ex.Contacts, err = s.Contacts.List(ctx, u.ID, ""); err != nil {
		return Export{}, err
	}
	if ex.Resumes, err = s.Resumes.List(ctx, u.ID, true); err != nil {
		return Export{}, err
	}
	if ex.Tailored, err = s.Tailored.List(ctx, u.ID); err != nil {
		return Export{}, err
	}
	list, err := s.Applications.List(ctx, u.ID, "")
	if err != nil {
		return Export{}, err
	}
	ex.Applications = make([]applications.Application, 0, len(list))
	for _, a := range list { // shortcut: one query per application, batch it if exports get slow
		full, err := s.Applications.Get(ctx, u.ID, a.ID)
		if err != nil {
			return Export{}, err
		}
		ex.Applications = append(ex.Applications, full)
	}
	return ex, nil
}
