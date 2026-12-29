package account_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/account"
	"github.com/offerbase/offerbase/internal/apitest"
	"github.com/offerbase/offerbase/internal/auth"
	"github.com/offerbase/offerbase/internal/dbtest"
	"github.com/offerbase/offerbase/internal/jobs"
	"github.com/offerbase/offerbase/internal/server"
)

type env struct {
	h     http.Handler
	users *auth.Service
	pool  *pgxpool.Pool
}

func setup(t *testing.T) (env, func(string) map[string]int) {
	pool := dbtest.New(t)
	h, _, _ := server.New(server.Config{Pool: pool, AllowSignup: true})
	counts := func(userID string) map[string]int {
		out := map[string]int{}
		for table, col := range map[string]string{"users": "id", "sessions": "user_id", "profiles": "owner_id",
			"evidence": "owner_id", "jobs": "owner_id", "applications": "owner_id", "application_events": "owner_id", "contacts": "owner_id", "ai_usage": "owner_id", "resumes": "owner_id", "tailored_resumes": "owner_id"} {
			var n int
			if err := pool.QueryRow(context.Background(), "select count(*) from "+table+" where "+col+"=$1", userID).Scan(&n); err != nil {
				t.Fatal(err)
			}
			out[table] = n
		}
		return out
	}
	return env{h, &auth.Service{Pool: pool, AllowSignup: true}, pool}, counts
}

func seed(t *testing.T, e env, c *http.Cookie) {
	t.Helper()
	do := func(method, path string, body any) []byte {
		w := apitest.Do(t, e.h, method, path, body, c)
		if w.Code >= 300 {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body)
		}
		return w.Body.Bytes()
	}
	do("PUT", "/api/profile", map[string]any{"full_name": "Ada"})
	do("POST", "/api/evidence", map[string]any{"kind": "skill", "title": "Go"})
	do("POST", "/api/evidence", map[string]any{"kind": "skill", "title": "SQL"})
	var j jobs.Job
	json.Unmarshal(do("POST", "/api/jobs", map[string]any{"company": "Acme", "title": "Eng"}), &j)
	var a struct{ ID string }
	json.Unmarshal(do("POST", "/api/applications", map[string]any{"job_id": j.ID}), &a)
	do("PATCH", "/api/applications/"+a.ID, map[string]any{"status": "applied", "next_step": "Email Grace", "next_step_due": "2027-01-05"})
	do("POST", "/api/contacts", map[string]any{"name": "Grace", "job_id": j.ID})
	// Tailored resumes come from the AI, which these tests don't configure; insert one directly.
	if _, err := e.pool.Exec(context.Background(), `insert into tailored_resumes(owner_id, job_id, content)
		select owner_id, id, '{"content":{"summary":"Tailored for Acme"},"provider":"builtin","model":"m","dropped":{"bullets":2}}' from jobs where id=$1`, j.ID); err != nil {
		t.Fatal(err)
	}
	do("POST", "/api/resumes", map[string]any{"name": "Main", "text": "Software engineer with five years of experience building web services in Go."})
}

func TestExportContainsEverything(t *testing.T) {
	e, _ := setup(t)
	_, c := apitest.NewUser(t, e.users)
	seed(t, e, c)
	w := apitest.Do(t, e.h, "GET", "/api/export", nil, c)
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Disposition"), "offerbase-export.json") {
		t.Fatalf("export: %d %v", w.Code, w.Header())
	}
	if strings.Contains(w.Body.String(), "password") {
		t.Fatal("export leaks password data")
	}
	var ex account.Export
	json.Unmarshal(w.Body.Bytes(), &ex)
	if ex.Profile.FullName != "Ada" || len(ex.Evidence) != 2 || len(ex.Jobs) != 1 ||
		len(ex.Applications) != 1 || len(ex.Contacts) != 1 || ex.Contacts[0].Name != "Grace" || len(ex.Applications[0].Events) != 2 || ex.User.ID == "" ||
		ex.Applications[0].NextStep != "Email Grace" || ex.Applications[0].NextStepDue == nil || *ex.Applications[0].NextStepDue != "2027-01-05" ||
		len(ex.Resumes) != 1 || !strings.Contains(ex.Resumes[0].Text, "five years") ||
		len(ex.Tailored) != 1 || ex.Tailored[0].Content.Summary != "Tailored for Acme" || ex.Tailored[0].Dropped != 2 {
		t.Fatalf("export contents: %+v", ex)
	}
}

func TestDeleteAccount(t *testing.T) {
	e, counts := setup(t)
	a, ca := apitest.NewUser(t, e.users)
	b, cb := apitest.NewUser(t, e.users)
	seed(t, e, ca)
	seed(t, e, cb)
	for _, id := range []string{a.ID, b.ID} { // usage rows only come from the free AI, which this test doesn't configure
		if _, err := e.pool.Exec(context.Background(), "insert into ai_usage(owner_id, day, calls) values($1, current_date, 3)", id); err != nil {
			t.Fatal(err)
		}
	}
	before := counts(b.ID)
	if w := apitest.Do(t, e.h, "DELETE", "/api/account", nil, ca); w.Code != 204 {
		t.Fatalf("delete: %d %s", w.Code, w.Body)
	}
	for table, n := range counts(a.ID) {
		if n != 0 {
			t.Errorf("%s still has %d rows for deleted user", table, n)
		}
	}
	if after := counts(b.ID); len(after) != len(before) || after["evidence"] != before["evidence"] || after["application_events"] != before["application_events"] || after["contacts"] != before["contacts"] || after["resumes"] != 1 || after["tailored_resumes"] != 1 || after["ai_usage"] != 1 {
		t.Fatalf("other user's data changed: %v -> %v", before, after)
	}
	if w := apitest.Do(t, e.h, "GET", "/api/me", nil, ca); w.Code != 401 {
		t.Fatalf("old cookie after delete: %d", w.Code)
	}
}

func TestHealthz(t *testing.T) {
	e, _ := setup(t)
	w := apitest.Do(t, e.h, "GET", "/healthz", nil, nil)
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != "ok" {
		t.Fatalf("healthz: %d %q", w.Code, w.Body)
	}
}
