package contacts_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/apitest"
	"github.com/offerbase/offerbase/internal/contacts"
	"github.com/offerbase/offerbase/internal/httpx"
	"github.com/offerbase/offerbase/internal/jobs"
	"github.com/offerbase/offerbase/internal/modtest"
)

func setup(t *testing.T) *modtest.Env {
	return modtest.Setup(t, func(pool *pgxpool.Pool, r *httpx.Router, req func(http.Handler) http.Handler) {
		js := &jobs.Service{Pool: pool}
		(&jobs.Handler{Svc: js}).Register(r, req)
		(&contacts.Handler{Svc: &contacts.Service{Pool: pool, Jobs: js}}).Register(r, req)
	})
}

func newJob(t *testing.T, e *modtest.Env, c *http.Cookie) string {
	t.Helper()
	var j jobs.Job
	w := apitest.Do(t, e.H, "POST", "/api/jobs", map[string]any{"company": "Acme", "title": "Eng"}, c)
	json.Unmarshal(w.Body.Bytes(), &j)
	if w.Code != 201 {
		t.Fatalf("job: %d %s", w.Code, w.Body)
	}
	return j.ID
}

func TestContactCRUD(t *testing.T) {
	e := setup(t)
	job := newJob(t, e, e.CookA)
	w := apitest.Do(t, e.H, "POST", "/api/contacts", map[string]any{"name": "  Grace Hopper ", "company": "Acme",
		"role": "Recruiter", "email": "grace@acme.example", "link": "https://example.com/grace", "notes": "met at meetup",
		"job_id": job, "last_contacted": "2026-11-01"}, e.CookA)
	var c contacts.Contact
	json.Unmarshal(w.Body.Bytes(), &c)
	if w.Code != 201 || c.ID == "" || c.Name != "Grace Hopper" || c.Company != "Acme" || c.Role != "Recruiter" ||
		c.Email != "grace@acme.example" || c.Link != "https://example.com/grace" || c.Notes != "met at meetup" ||
		c.JobID == nil || *c.JobID != job || c.LastContacted == nil || *c.LastContacted != "2026-11-01" {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	// Defaults: nullable fields are null, strings empty.
	w = apitest.Do(t, e.H, "POST", "/api/contacts", map[string]any{"name": "Ada"}, e.CookA)
	var raw map[string]any
	json.Unmarshal(w.Body.Bytes(), &raw)
	if w.Code != 201 || raw["job_id"] != nil || raw["last_contacted"] != nil || raw["email"] != "" || raw["notes"] != "" {
		t.Fatalf("create defaults: %d %s", w.Code, w.Body)
	}

	var got contacts.Contact
	json.Unmarshal(apitest.Do(t, e.H, "GET", "/api/contacts/"+c.ID, nil, e.CookA).Body.Bytes(), &got)
	if got.ID != c.ID || got.Name != "Grace Hopper" {
		t.Fatalf("get: %+v", got)
	}
	var all []contacts.Contact
	json.Unmarshal(apitest.Do(t, e.H, "GET", "/api/contacts", nil, e.CookA).Body.Bytes(), &all)
	if len(all) != 2 || all[0].Name != "Ada" || all[1].ID != c.ID {
		t.Fatalf("list newest first: %+v", all)
	}
	// job_id filter.
	all = nil
	json.Unmarshal(apitest.Do(t, e.H, "GET", "/api/contacts?job_id="+job, nil, e.CookA).Body.Bytes(), &all)
	if len(all) != 1 || all[0].ID != c.ID {
		t.Fatalf("filter: %+v", all)
	}
	if w := apitest.Do(t, e.H, "GET", "/api/contacts?job_id=nope", nil, e.CookA); w.Code != 400 {
		t.Fatalf("bad filter: %d", w.Code)
	}

	if w := apitest.Do(t, e.H, "DELETE", "/api/contacts/"+c.ID, nil, e.CookA); w.Code != 204 {
		t.Fatalf("delete: %d", w.Code)
	}
	if w := apitest.Do(t, e.H, "GET", "/api/contacts/"+c.ID, nil, e.CookA); w.Code != 404 {
		t.Fatalf("get after delete: %d", w.Code)
	}
}

func TestContactPatch(t *testing.T) {
	e := setup(t)
	job, job2 := newJob(t, e, e.CookA), newJob(t, e, e.CookA)
	var c contacts.Contact
	json.Unmarshal(apitest.Do(t, e.H, "POST", "/api/contacts", map[string]any{"name": "Grace", "email": "g@x.example",
		"job_id": job, "last_contacted": "2026-11-01"}, e.CookA).Body.Bytes(), &c)
	path := "/api/contacts/" + c.ID

	var got contacts.Contact
	w := apitest.Do(t, e.H, "PATCH", path, map[string]any{"role": "CTO", "job_id": job2}, e.CookA)
	json.Unmarshal(w.Body.Bytes(), &got)
	if w.Code != 200 || got.Role != "CTO" || got.Name != "Grace" || got.Email != "g@x.example" || *got.JobID != job2 ||
		*got.LastContacted != "2026-11-01" || !got.CreatedAt.Equal(c.CreatedAt) {
		t.Fatalf("patch: %d %s", w.Code, w.Body)
	}
	// Explicit null clears job_id and last_contacted; other fields stay.
	got = contacts.Contact{}
	w = apitest.Do(t, e.H, "PATCH", path, map[string]any{"job_id": nil, "last_contacted": nil}, e.CookA)
	json.Unmarshal(w.Body.Bytes(), &got)
	if w.Code != 200 || got.JobID != nil || got.LastContacted != nil || got.Role != "CTO" {
		t.Fatalf("patch nulls: %d %s", w.Code, w.Body)
	}
	got = contacts.Contact{}
	json.Unmarshal(apitest.Do(t, e.H, "GET", path, nil, e.CookA).Body.Bytes(), &got)
	if got.JobID != nil || got.LastContacted != nil {
		t.Fatalf("not persisted: %+v", got)
	}

	for _, body := range []map[string]any{
		{"name": "   "},
		{"name": nil},
		{"email": nil},
		{"email": "not-an-email"},
		{"link": "javascript:alert(1)"},
		{"notes": strings.Repeat("n", 10001)},
		{"last_contacted": "yesterday"},
		{"job_id": "nope"},
		{"job_id": "00000000-0000-0000-0000-000000000000"},
		{"owner_id": e.B.ID}, // unknown key
	} {
		if w := apitest.Do(t, e.H, "PATCH", path, body, e.CookA); w.Code != 400 {
			t.Errorf("%.80v: %d %.200s", body, w.Code, w.Body)
		}
	}
}

func TestContactValidation(t *testing.T) {
	e := setup(t)
	for _, body := range []map[string]any{
		{},
		{"name": ""},
		{"name": "  "},
		{"name": strings.Repeat("x", 201)},
		{"name": "A", "email": "Grace <g@x.example>"},
		{"name": "A", "email": "nope"},
		{"name": "A", "link": "ftp://example.com"},
		{"name": "A", "notes": strings.Repeat("n", 10001)},
		{"name": "A", "last_contacted": "2026-02-30"},
		{"name": "A", "job_id": "not-a-uuid"},
		{"name": "A", "job_id": "00000000-0000-0000-0000-000000000000"},
		{"name": "A", "extra": true},
	} {
		if w := apitest.Do(t, e.H, "POST", "/api/contacts", body, e.CookA); w.Code != 400 {
			t.Errorf("%.80v: %d %.200s", body, w.Code, w.Body)
		}
	}
}

func TestContactOwnerIsolation(t *testing.T) {
	e := setup(t)
	jobB := newJob(t, e, e.CookB)
	var c contacts.Contact
	json.Unmarshal(apitest.Do(t, e.H, "POST", "/api/contacts", map[string]any{"name": "Grace"}, e.CookA).Body.Bytes(), &c)
	path := "/api/contacts/" + c.ID

	// B cannot see, change or delete A's contact.
	if w := apitest.Do(t, e.H, "GET", path, nil, e.CookB); w.Code != 404 {
		t.Errorf("B get: %d", w.Code)
	}
	if w := apitest.Do(t, e.H, "PATCH", path, map[string]any{"name": "Hacked"}, e.CookB); w.Code != 404 {
		t.Errorf("B patch: %d", w.Code)
	}
	if w := apitest.Do(t, e.H, "DELETE", path, nil, e.CookB); w.Code != 404 {
		t.Errorf("B delete: %d", w.Code)
	}
	var list []contacts.Contact
	json.Unmarshal(apitest.Do(t, e.H, "GET", "/api/contacts", nil, e.CookB).Body.Bytes(), &list)
	if len(list) != 0 {
		t.Errorf("B list: %+v", list)
	}
	// A cannot attach B's job, on create or patch.
	if w := apitest.Do(t, e.H, "POST", "/api/contacts", map[string]any{"name": "X", "job_id": jobB}, e.CookA); w.Code != 400 ||
		!strings.Contains(w.Body.String(), "unknown job") {
		t.Errorf("attach other job on create: %d %s", w.Code, w.Body)
	}
	if w := apitest.Do(t, e.H, "PATCH", path, map[string]any{"job_id": jobB}, e.CookA); w.Code != 400 {
		t.Errorf("attach other job on patch: %d %s", w.Code, w.Body)
	}
	var got contacts.Contact
	json.Unmarshal(apitest.Do(t, e.H, "GET", path, nil, e.CookA).Body.Bytes(), &got)
	if got.Name != "Grace" || got.JobID != nil {
		t.Errorf("contact changed: %+v", got)
	}
}

func TestContactJobDeleteUnlinks(t *testing.T) {
	e := setup(t)
	job := newJob(t, e, e.CookA)
	var c contacts.Contact
	json.Unmarshal(apitest.Do(t, e.H, "POST", "/api/contacts", map[string]any{"name": "Grace", "job_id": job}, e.CookA).Body.Bytes(), &c)
	if w := apitest.Do(t, e.H, "DELETE", "/api/jobs/"+job, nil, e.CookA); w.Code != 204 {
		t.Fatalf("delete job: %d", w.Code)
	}
	var got contacts.Contact
	w := apitest.Do(t, e.H, "GET", "/api/contacts/"+c.ID, nil, e.CookA)
	json.Unmarshal(w.Body.Bytes(), &got)
	if w.Code != 200 || got.JobID != nil {
		t.Fatalf("after job delete: %d %s", w.Code, w.Body)
	}
}
