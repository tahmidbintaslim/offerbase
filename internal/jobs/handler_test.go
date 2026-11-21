package jobs_test

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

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

func TestJobCaptureNewFields(t *testing.T) {
	e := setup(t)
	w := apitest.Do(t, e.H, "POST", "/api/jobs", map[string]any{"company": "Acme", "title": "Eng",
		"salary_min": 100000, "salary_max": 140000, "salary_currency": "USD", "deadline": "2027-01-31", "excitement": 4,
		"notes": map[string]any{"type": "doc", "content": []any{map[string]any{"type": "paragraph"}}}}, e.CookA)
	var j jobs.Job
	json.Unmarshal(w.Body.Bytes(), &j)
	if w.Code != 201 || j.SalaryMin == nil || *j.SalaryMin != 100000 || j.SalaryMax == nil || *j.SalaryMax != 140000 ||
		j.SalaryCurrency != "USD" || j.Deadline == nil || *j.Deadline != "2027-01-31" || j.Excitement == nil || *j.Excitement != 4 ||
		j.Notes["type"] != "doc" || len(j.Notes["content"].([]any)) != 1 {
		t.Fatalf("capture with fields: %d %s", w.Code, w.Body)
	}
	// Defaults: nullable fields are null, notes is an empty object (never null).
	w = apitest.Do(t, e.H, "POST", "/api/jobs", map[string]any{"company": "Acme", "title": "Eng"}, e.CookA)
	var raw map[string]any
	json.Unmarshal(w.Body.Bytes(), &raw)
	notes, isObj := raw["notes"].(map[string]any)
	if w.Code != 201 || raw["salary_min"] != nil || raw["deadline"] != nil || raw["excitement"] != nil ||
		raw["salary_currency"] != "" || !isObj || len(notes) != 0 {
		t.Fatalf("capture defaults: %d %s", w.Code, w.Body)
	}
	for _, extra := range []map[string]any{
		{"salary_min": -1},
		{"salary_min": 10, "salary_max": 5},
		{"salary_max": 3000000000},
		{"salary_min": 1.5},
		{"salary_currency": "USDX"},
		{"deadline": "31/01/2027"},
		{"deadline": "2027-02-30"},
		{"excitement": 0},
		{"excitement": 6},
		{"notes": []any{1}},
		{"notes": "text"},
	} {
		body := map[string]any{"company": "A", "title": "B"}
		for k, v := range extra {
			body[k] = v
		}
		if w := apitest.Do(t, e.H, "POST", "/api/jobs", body, e.CookA); w.Code != 400 {
			t.Errorf("%v: %d %s", extra, w.Code, w.Body)
		}
	}
}

func TestJobPatch(t *testing.T) {
	e := setup(t)
	var j, other, got jobs.Job
	json.Unmarshal(apitest.Do(t, e.H, "POST", "/api/jobs", acme, e.CookA).Body.Bytes(), &j)
	json.Unmarshal(apitest.Do(t, e.H, "POST", "/api/jobs", map[string]any{"url": "https://example.com/2",
		"company": "Other", "title": "Eng"}, e.CookA).Body.Bytes(), &other)
	path := "/api/jobs/" + j.ID
	// Make the updated_at bump observable regardless of clock resolution.
	if _, err := e.Pool.Exec(t.Context(), "update jobs set updated_at = now() - interval '1 hour' where id=$1", j.ID); err != nil {
		t.Fatal(err)
	}

	doc := map[string]any{"type": "doc", "content": []any{map[string]any{"type": "text", "text": "ask about on-call", "bold": true, "n": 2.5}}}
	w := apitest.Do(t, e.H, "PATCH", path, map[string]any{"title": "Staff Engineer", "location": "Remote",
		"description": "Go and Postgres", "url": "https://example.com/1", "salary_min": 100, "salary_max": 200,
		"salary_currency": "EUR", "deadline": "2027-03-01", "excitement": 5, "notes": doc}, e.CookA)
	json.Unmarshal(w.Body.Bytes(), &got)
	if w.Code != 200 || got.Title != "Staff Engineer" || got.Company != "Acme" || got.Location != "Remote" ||
		got.Description != "Go and Postgres" || got.URL != "https://example.com/1" || *got.SalaryMin != 100 ||
		*got.SalaryMax != 200 || got.SalaryCurrency != "EUR" || *got.Deadline != "2027-03-01" || *got.Excitement != 5 ||
		got.Source != "manual" || !got.CreatedAt.Equal(j.CreatedAt) || got.UpdatedAt.Before(time.Now().Add(-time.Minute)) {
		t.Fatalf("patch: %d %s", w.Code, w.Body)
	}
	if !reflect.DeepEqual(got.Notes, doc) {
		t.Fatalf("notes round-trip: got %v want %v", got.Notes, doc)
	}

	// Omitted fields are unchanged; explicit null clears the nullable ones.
	w = apitest.Do(t, e.H, "PATCH", path, map[string]any{"company": "Acme Corp", "salary_min": nil, "deadline": nil, "excitement": nil}, e.CookA)
	got = jobs.Job{}
	json.Unmarshal(w.Body.Bytes(), &got)
	if w.Code != 200 || got.Company != "Acme Corp" || got.Title != "Staff Engineer" || got.SalaryMin != nil || got.Deadline != nil ||
		got.Excitement != nil || got.SalaryMax == nil || *got.SalaryMax != 200 || got.SalaryCurrency != "EUR" || !reflect.DeepEqual(got.Notes, doc) {
		t.Fatalf("patch nulls: %d %s", w.Code, w.Body)
	}
	// The change is persisted, and an empty patch is a no-op.
	if w = apitest.Do(t, e.H, "PATCH", path, map[string]any{}, e.CookA); w.Code != 200 {
		t.Fatalf("empty patch: %d %s", w.Code, w.Body)
	}
	var fetched jobs.Job
	json.Unmarshal(apitest.Do(t, e.H, "GET", path, nil, e.CookA).Body.Bytes(), &fetched)
	if fetched.Company != "Acme Corp" || fetched.SalaryMin != nil || *fetched.SalaryMax != 200 {
		t.Fatalf("get after patch: %+v", fetched)
	}

	big := map[string]any{"type": "doc", "text": strings.Repeat("x", 210*1024)}
	for _, body := range []map[string]any{
		{"salary_min": 300}, // above the stored salary_max of 200
		{"salary_min": 10, "salary_max": 5},
		{"salary_max": -1},
		{"excitement": 6},
		{"excitement": "high"},
		{"deadline": "tomorrow"},
		{"salary_currency": "EURO"},
		{"title": ""},
		{"title": nil}, // not nullable
		{"company": strings.Repeat("c", 201)},
		{"url": "ftp://example.com"},
		{"notes": big},
		{"notes": nil},
		{"notes": []any{}},
		{"source": "ats"}, // not editable
		{"id": other.ID},
	} {
		if w := apitest.Do(t, e.H, "PATCH", path, body, e.CookA); w.Code != 400 {
			t.Errorf("%.80v: %d %.200s", body, w.Code, w.Body)
		}
	}

	// Another user's job, an unknown id and a malformed id are all 404.
	for _, p := range []string{path, "/api/jobs/00000000-0000-0000-0000-000000000000", "/api/jobs/nope"} {
		c := e.CookA
		if p == path {
			c = e.CookB
		}
		if w := apitest.Do(t, e.H, "PATCH", p, map[string]any{"title": "Hacked"}, c); w.Code != 404 {
			t.Errorf("PATCH %s: %d", p, w.Code)
		}
	}
	// A URL already used by another of the owner's jobs conflicts; clearing the URL never does.
	if w := apitest.Do(t, e.H, "PATCH", path, map[string]any{"url": other.URL}, e.CookA); w.Code != 409 {
		t.Errorf("url conflict: %d %s", w.Code, w.Body)
	}
	if w := apitest.Do(t, e.H, "PATCH", path, map[string]any{"url": ""}, e.CookA); w.Code != 200 {
		t.Errorf("clear url: %d %s", w.Code, w.Body)
	}
	json.Unmarshal(apitest.Do(t, e.H, "GET", path, nil, e.CookA).Body.Bytes(), &fetched)
	if fetched.Title != "Staff Engineer" {
		t.Fatalf("job changed by rejected patches: %+v", fetched)
	}
}

func TestCaptureRejectsNonEnglish(t *testing.T) {
	e := setup(t)
	w := apitest.Do(t, e.H, "POST", "/api/jobs", map[string]any{"title": "Backend-Entwickler", "company": "Acme",
		"description": "Wir suchen einen erfahrenen Backend-Entwickler für unser Zahlungsteam. Du entwirfst APIs, betreibst Postgres im großen Maßstab und betreust zwei Entwickler. Du hast fünf Jahre Erfahrung mit Go."}, e.CookA)
	if w.Code != 422 || !strings.Contains(w.Body.String(), "English only") {
		t.Fatalf("german job: %d %s", w.Code, w.Body)
	}
}

// Editing notes or details must not be blocked by the English check when the title and description don't change
// (e.g. jobs saved before the rule).
func TestLanguageCheckOnlyOnTextChanges(t *testing.T) {
	e := setup(t)
	w := apitest.Do(t, e.H, "POST", "/api/jobs", map[string]any{"title": "Engineer", "company": "Acme"}, e.CookA)
	var j jobs.Job
	json.Unmarshal(w.Body.Bytes(), &j)
	german := "Wir suchen einen erfahrenen Backend-Entwickler für unser Zahlungsteam. Du entwirfst APIs, betreibst Postgres im großen Maßstab und betreust zwei Entwickler."
	if _, err := e.Pool.Exec(context.Background(), "update jobs set description=$1 where id=$2", german, j.ID); err != nil {
		t.Fatal(err)
	}
	path := "/api/jobs/" + j.ID
	if w := apitest.Do(t, e.H, "PATCH", path, map[string]any{"notes": map[string]any{"type": "doc"}, "excitement": 4}, e.CookA); w.Code != 200 {
		t.Fatalf("notes/details edit blocked: %d %s", w.Code, w.Body)
	}
	if w := apitest.Do(t, e.H, "PATCH", path, map[string]any{"description": german + " Mehr Text."}, e.CookA); w.Code != 422 {
		t.Fatalf("changing the description must still be checked: %d %s", w.Code, w.Body)
	}
}
