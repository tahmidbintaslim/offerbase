package applications_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/apitest"
	"github.com/offerbase/offerbase/internal/applications"
	"github.com/offerbase/offerbase/internal/httpx"
	"github.com/offerbase/offerbase/internal/jobs"
	"github.com/offerbase/offerbase/internal/modtest"
)

func setup(t *testing.T) *modtest.Env {
	return modtest.Setup(t, func(pool *pgxpool.Pool, r *httpx.Router, req func(http.Handler) http.Handler) {
		js := &jobs.Service{Pool: pool}
		(&jobs.Handler{Svc: js}).Register(r, req)
		(&applications.Handler{Svc: &applications.Service{Pool: pool, Jobs: js}}).Register(r, req)
	})
}

func newJob(t *testing.T, e *modtest.Env, c *http.Cookie) string {
	t.Helper()
	w := apitest.Do(t, e.H, "POST", "/api/jobs", map[string]any{"company": "Acme", "title": "Engineer"}, c)
	var j jobs.Job
	json.Unmarshal(w.Body.Bytes(), &j)
	return j.ID
}

func patch(t *testing.T, e *modtest.Env, id string, body map[string]any) (int, applications.Application) {
	t.Helper()
	w := apitest.Do(t, e.H, "PATCH", "/api/applications/"+id, body, e.CookA)
	var a applications.Application
	json.Unmarshal(w.Body.Bytes(), &a)
	return w.Code, a
}

func get(t *testing.T, e *modtest.Env, id string) applications.Application {
	t.Helper()
	w := apitest.Do(t, e.H, "GET", "/api/applications/"+id, nil, e.CookA)
	var a applications.Application
	json.Unmarshal(w.Body.Bytes(), &a)
	return a
}

func TestApplicationLifecycle(t *testing.T) {
	e := setup(t)
	jobID := newJob(t, e, e.CookA)
	w := apitest.Do(t, e.H, "POST", "/api/applications", map[string]any{"job_id": jobID}, e.CookA)
	var a applications.Application
	json.Unmarshal(w.Body.Bytes(), &a)
	if w.Code != 201 || a.Status != "saved" {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	if got := get(t, e, a.ID); len(got.Events) != 1 || got.Events[0].FromStatus != nil || got.Events[0].ToStatus != "saved" {
		t.Fatalf("initial events: %+v", got.Events)
	}
	if code, got := patch(t, e, a.ID, map[string]any{"status": "applied"}); code != 200 || got.AppliedAt == nil {
		t.Fatalf("applied: %d %+v", code, got)
	}
	patch(t, e, a.ID, map[string]any{"status": "interviewing"})
	got := get(t, e, a.ID)
	if len(got.Events) != 3 || *got.Events[2].FromStatus != "applied" || got.Events[2].ToStatus != "interviewing" {
		t.Fatalf("events after interviewing: %+v", got.Events)
	}
	if code, _ := patch(t, e, a.ID, map[string]any{"notes": "Recruiter: Sam"}); code != 200 {
		t.Fatalf("notes patch: %d", code)
	}
	if got := get(t, e, a.ID); len(got.Events) != 3 || got.Notes != "Recruiter: Sam" {
		t.Fatalf("notes-only patch changed events: %+v", got)
	}
	if code, _ := patch(t, e, a.ID, map[string]any{"status": "ghosted"}); code != 400 {
		t.Fatalf("invalid status: %d", code)
	}
	if w := apitest.Do(t, e.H, "POST", "/api/applications", map[string]any{"job_id": jobID}, e.CookA); w.Code != 409 {
		t.Fatalf("duplicate: %d", w.Code)
	}
	w = apitest.Do(t, e.H, "GET", "/api/applications?status=interviewing", nil, e.CookA)
	var list []applications.Application
	json.Unmarshal(w.Body.Bytes(), &list)
	if len(list) != 1 || list[0].ID != a.ID {
		t.Fatalf("status filter: %s", w.Body)
	}
}

func TestDeleteJobCascades(t *testing.T) {
	e := setup(t)
	jobID := newJob(t, e, e.CookA)
	w := apitest.Do(t, e.H, "POST", "/api/applications", map[string]any{"job_id": jobID}, e.CookA)
	var a applications.Application
	json.Unmarshal(w.Body.Bytes(), &a)
	if w := apitest.Do(t, e.H, "DELETE", "/api/jobs/"+jobID, nil, e.CookA); w.Code != 204 {
		t.Fatalf("delete job: %d", w.Code)
	}
	if w := apitest.Do(t, e.H, "GET", "/api/applications/"+a.ID, nil, e.CookA); w.Code != 404 {
		t.Fatalf("application after job delete: %d", w.Code)
	}
}

func TestTrackerIsolation(t *testing.T) {
	e := setup(t)
	jobID := newJob(t, e, e.CookA)
	w := apitest.Do(t, e.H, "POST", "/api/applications", map[string]any{"job_id": jobID}, e.CookA)
	var a applications.Application
	json.Unmarshal(w.Body.Bytes(), &a)
	checks := []struct {
		method, path string
		body         any
	}{
		{"GET", "/api/jobs/" + jobID, nil},
		{"DELETE", "/api/jobs/" + jobID, nil},
		{"POST", "/api/applications", map[string]any{"job_id": jobID}},
		{"GET", "/api/applications/" + a.ID, nil},
		{"PATCH", "/api/applications/" + a.ID, map[string]any{"status": "rejected"}},
	}
	for _, c := range checks {
		if w := apitest.Do(t, e.H, c.method, c.path, c.body, e.CookB); w.Code != 404 {
			t.Errorf("B %s %s: %d", c.method, c.path, w.Code)
		}
	}
	if got := get(t, e, a.ID); got.Status != "saved" {
		t.Fatalf("A's application changed: %+v", got)
	}
}

func TestNextStep(t *testing.T) {
	e := setup(t)
	w := apitest.Do(t, e.H, "POST", "/api/applications", map[string]any{"job_id": newJob(t, e, e.CookA)}, e.CookA)
	var a applications.Application
	json.Unmarshal(w.Body.Bytes(), &a)
	if a.NextStep != "" || a.NextStepDue != nil {
		t.Fatalf("a new application should have no next step: %+v", a)
	}

	code, got := patch(t, e, a.ID, map[string]any{"next_step": "  Email Sam  ", "next_step_due": "2027-01-05"})
	if code != 200 || got.NextStep != "Email Sam" || got.NextStepDue == nil || *got.NextStepDue != "2027-01-05" {
		t.Fatalf("set: %d %+v", code, got)
	}

	// Other patches leave it alone, and setting it is not a status change.
	patch(t, e, a.ID, map[string]any{"notes": "x"})
	if got := get(t, e, a.ID); got.NextStep != "Email Sam" || got.NextStepDue == nil || len(got.Events) != 1 {
		t.Fatalf("after a notes patch: %+v", got)
	}

	for name, body := range map[string]map[string]any{
		"not a date":          {"next_step_due": "tomorrow"},
		"impossible date":     {"next_step_due": "2027-02-30"},
		"over 200 characters": {"next_step": strings.Repeat("é", 201)},
		"a date with no step": {"next_step": " ", "next_step_due": "2027-01-05"},
	} {
		if code, _ := patch(t, e, a.ID, body); code != 400 {
			t.Errorf("%s: got %d, want 400", name, code)
		}
	}
	if code, _ := patch(t, e, a.ID, map[string]any{"next_step": strings.Repeat("é", 200)}); code != 200 {
		t.Errorf("200 characters: got %d, want 200", code)
	}

	if _, got := patch(t, e, a.ID, map[string]any{"next_step_due": nil}); got.NextStepDue != nil || got.NextStep == "" {
		t.Fatalf("null should clear only the date: %+v", got)
	}
	if code, _ := patch(t, e, a.ID, map[string]any{"next_step": nil}); code != 400 {
		t.Errorf("null step: got %d, want 400", code)
	}

	// Clearing the step clears its date too: a date with nothing to do would be overdue forever.
	patch(t, e, a.ID, map[string]any{"next_step_due": "2027-01-05"})
	if code, got := patch(t, e, a.ID, map[string]any{"next_step": ""}); code != 200 || got.NextStep != "" || got.NextStepDue != nil {
		t.Fatalf("clear: %d %+v", code, got)
	}
}
