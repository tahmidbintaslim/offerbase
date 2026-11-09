package jobs_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/apitest"
	"github.com/offerbase/offerbase/internal/httpx"
	"github.com/offerbase/offerbase/internal/jobs"
	"github.com/offerbase/offerbase/internal/modtest"
)

func setup(t *testing.T) *modtest.Env {
	return modtest.Setup(t, func(pool *pgxpool.Pool, r *httpx.Router, req func(http.Handler) http.Handler) {
		(&jobs.Handler{Svc: &jobs.Service{Pool: pool}}).Register(r, req)
	})
}

var acme = map[string]any{"url": "https://boards.greenhouse.io/acme/jobs/1", "company": "Acme", "title": "Backend Engineer"}

func TestJobCaptureIdempotent(t *testing.T) {
	e := setup(t)
	w := apitest.Do(t, e.H, "POST", "/api/jobs", acme, e.CookA)
	var first, second jobs.Job
	json.Unmarshal(w.Body.Bytes(), &first)
	if w.Code != 201 || first.ID == "" || first.Source != "manual" {
		t.Fatalf("first capture: %d %s", w.Code, w.Body)
	}
	w = apitest.Do(t, e.H, "POST", "/api/jobs", acme, e.CookA)
	json.Unmarshal(w.Body.Bytes(), &second)
	if w.Code != 200 || second.ID != first.ID {
		t.Fatalf("second capture: %d %s", w.Code, w.Body)
	}
	w = apitest.Do(t, e.H, "GET", "/api/jobs", nil, e.CookA)
	var all []jobs.Job
	json.Unmarshal(w.Body.Bytes(), &all)
	if len(all) != 1 {
		t.Fatalf("list: %v", all)
	}
	// Same URL for another user is a separate job.
	if w := apitest.Do(t, e.H, "POST", "/api/jobs", acme, e.CookB); w.Code != 201 {
		t.Fatalf("B capture: %d", w.Code)
	}
	// Jobs without URL are never deduplicated.
	noURL := map[string]any{"company": "Acme", "title": "Backend Engineer"}
	apitest.Do(t, e.H, "POST", "/api/jobs", noURL, e.CookA)
	if w := apitest.Do(t, e.H, "POST", "/api/jobs", noURL, e.CookA); w.Code != 201 {
		t.Fatalf("no-url capture: %d", w.Code)
	}
}

func TestJobValidation(t *testing.T) {
	e := setup(t)
	for _, body := range []map[string]any{
		{"url": "javascript:alert(1)", "company": "A", "title": "B"},
		{"company": "A"},
		{"title": "B"},
		{"company": "A", "title": "B", "source": "scraper"},
	} {
		if w := apitest.Do(t, e.H, "POST", "/api/jobs", body, e.CookA); w.Code != 400 {
			t.Errorf("%v: %d", body, w.Code)
		}
	}
}
