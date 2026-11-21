// Package server wires every module into one HTTP handler.
package server

import (
	"io/fs"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/account"
	"github.com/offerbase/offerbase/internal/ai"
	"github.com/offerbase/offerbase/internal/applications"
	"github.com/offerbase/offerbase/internal/auth"
	"github.com/offerbase/offerbase/internal/contacts"
	"github.com/offerbase/offerbase/internal/evidence"
	"github.com/offerbase/offerbase/internal/httpx"
	"github.com/offerbase/offerbase/internal/jobimport"
	"github.com/offerbase/offerbase/internal/jobs"
	"github.com/offerbase/offerbase/internal/profile"
	"github.com/offerbase/offerbase/internal/resumes"
	"github.com/offerbase/offerbase/internal/review"
	"github.com/offerbase/offerbase/internal/tailor"
	"github.com/offerbase/offerbase/internal/webui"
)

type Config struct {
	Pool          *pgxpool.Pool
	AllowSignup   bool
	SecureCookies bool
	Web           fs.FS // built web UI; nil serves the API only
	// ClerkPublishableKey enables hosted sign-in with Clerk; empty keeps local password accounts only.
	ClerkPublishableKey    string
	ClerkAuthorizedParties []string
	AI                     ai.Config
}

// New returns the app handler and the list of API route patterns (for the spec test).
func New(cfg Config) (http.Handler, []string, error) {
	authSvc := &auth.Service{Pool: cfg.Pool, AllowSignup: cfg.AllowSignup}
	authH := &auth.Handler{Svc: authSvc, SecureCookies: cfg.SecureCookies}
	csp := webui.CSP
	if cfg.ClerkPublishableKey != "" {
		issuer, err := auth.IssuerFromPublishableKey(cfg.ClerkPublishableKey)
		if err != nil {
			return nil, nil, err
		}
		authH.Clerk = &auth.Clerk{Issuer: issuer, AuthorizedParties: cfg.ClerkAuthorizedParties}
		authH.PublishableKey = cfg.ClerkPublishableKey
		csp = webui.ClerkCSP(issuer)
	}
	profileSvc := &profile.Service{Pool: cfg.Pool}
	evidenceSvc := &evidence.Service{Pool: cfg.Pool}
	jobsSvc := &jobs.Service{Pool: cfg.Pool}
	appsSvc := &applications.Service{Pool: cfg.Pool, Jobs: jobsSvc}
	contactsSvc := &contacts.Service{Pool: cfg.Pool, Jobs: jobsSvc}

	r := httpx.NewRouter()
	authH.Register(r)
	(&profile.Handler{Svc: profileSvc}).Register(r, authH.Require)
	(&evidence.Handler{Svc: evidenceSvc}).Register(r, authH.Require)
	(&jobs.Handler{Svc: jobsSvc}).Register(r, authH.Require)
	(&jobimport.Handler{Imp: &jobimport.Importer{Jobs: jobsSvc}}).Register(r, authH.Require)
	(&applications.Handler{Svc: appsSvc}).Register(r, authH.Require)
	(&contacts.Handler{Svc: contactsSvc}).Register(r, authH.Require)
	aiSvc := &ai.Service{Pool: cfg.Pool, Jobs: jobsSvc, Evidence: evidenceSvc, Cfg: cfg.AI}
	resumesSvc := &resumes.Service{Pool: cfg.Pool, Evidence: evidenceSvc, AI: aiSvc}
	(&ai.Handler{Svc: aiSvc}).Register(r, authH.Require)
	(&resumes.Handler{Svc: resumesSvc}).Register(r, authH.Require)
	(&review.Handler{Svc: &review.Service{Resumes: resumesSvc, Jobs: jobsSvc, AI: aiSvc}}).Register(r, authH.Require)
	tailorSvc := &tailor.Service{Pool: cfg.Pool, AI: aiSvc, Jobs: jobsSvc, Evidence: evidenceSvc, Profile: profileSvc}
	(&tailor.Handler{Svc: tailorSvc}).Register(r, authH.Require)
	(&account.Handler{Auth: authH, Svc: &account.Service{Auth: authSvc, Profile: profileSvc, Evidence: evidenceSvc,
		Jobs: jobsSvc, Applications: appsSvc, Contacts: contactsSvc, Resumes: resumesSvc, Tailored: tailorSvc}}).Register(r, authH.Require)

	r.Mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, req *http.Request) {
		if err := cfg.Pool.Ping(req.Context()); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok\n"))
	})
	if cfg.Web != nil {
		r.Mux.Handle("/", webui.Handler(cfg.Web, csp))
	} else { // API-only (e.g. the Vercel function): unknown paths still get a JSON 404
		r.Mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
			httpx.JSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		})
	}
	return httpx.RequireClientHeader(r.Mux), r.Patterns, nil
}
