package evidence_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/apitest"
	"github.com/offerbase/offerbase/internal/evidence"
	"github.com/offerbase/offerbase/internal/httpx"
	"github.com/offerbase/offerbase/internal/modtest"
)

func setup(t *testing.T) *modtest.Env {
	return modtest.Setup(t, func(pool *pgxpool.Pool, r *httpx.Router, req func(http.Handler) http.Handler) {
		(&evidence.Handler{Svc: &evidence.Service{Pool: pool}}).Register(r, req)
	})
}

func create(t *testing.T, e *modtest.Env, c *http.Cookie, body map[string]any) evidence.Item {
	t.Helper()
	w := apitest.Do(t, e.H, "POST", "/api/evidence", body, c)
	if w.Code != 201 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	var it evidence.Item
	json.Unmarshal(w.Body.Bytes(), &it)
	return it
}

func list(t *testing.T, e *modtest.Env, c *http.Cookie, query string) []evidence.Item {
	t.Helper()
	w := apitest.Do(t, e.H, "GET", "/api/evidence"+query, nil, c)
	if w.Code != 200 {
		t.Fatalf("list: %d %s", w.Code, w.Body)
	}
	var items []evidence.Item
	json.Unmarshal(w.Body.Bytes(), &items)
	return items
}

func TestEvidenceCRUD(t *testing.T) {
	e := setup(t)
	it := create(t, e, e.CookA, map[string]any{"kind": "achievement", "title": "Cut p95 latency 40%"})
	if it.Verified || it.Source != "manual" || it.ID == "" {
		t.Fatalf("created %+v", it)
	}
	if got := list(t, e, e.CookA, "?verified=true"); len(got) != 0 {
		t.Fatalf("unverified item listed as verified: %v", got)
	}
	w := apitest.Do(t, e.H, "PATCH", "/api/evidence/"+it.ID, map[string]any{"verified": true}, e.CookA)
	if w.Code != 200 {
		t.Fatalf("patch: %d %s", w.Code, w.Body)
	}
	if got := list(t, e, e.CookA, "?verified=true"); len(got) != 1 || got[0].ID != it.ID {
		t.Fatalf("verified list: %v", got)
	}
	if w := apitest.Do(t, e.H, "DELETE", "/api/evidence/"+it.ID, nil, e.CookA); w.Code != 204 {
		t.Fatalf("delete: %d", w.Code)
	}
	if w := apitest.Do(t, e.H, "GET", "/api/evidence/"+it.ID, nil, e.CookA); w.Code != 404 {
		t.Fatalf("get after delete: %d", w.Code)
	}
	if w := apitest.Do(t, e.H, "GET", "/api/evidence/not-a-uuid", nil, e.CookA); w.Code != 404 {
		t.Fatalf("malformed id: %d", w.Code)
	}
}

func TestEvidenceSearch(t *testing.T) {
	e := setup(t)
	a := create(t, e, e.CookA, map[string]any{"kind": "project", "title": "Go microservices migration"})
	create(t, e, e.CookA, map[string]any{"kind": "achievement", "title": "Led design reviews"})
	got := list(t, e, e.CookA, "?q=microservices")
	if len(got) != 1 || got[0].ID != a.ID {
		t.Fatalf("search: %v", got)
	}
	if got := list(t, e, e.CookA, "?kind=achievement"); len(got) != 1 {
		t.Fatalf("kind filter: %v", got)
	}
}

func TestEvidenceValidation(t *testing.T) {
	e := setup(t)
	for _, body := range []map[string]any{
		{"kind": "hobby", "title": "x"},
		{"kind": "skill", "title": ""},
	} {
		if w := apitest.Do(t, e.H, "POST", "/api/evidence", body, e.CookA); w.Code != 400 {
			t.Errorf("%v: %d", body, w.Code)
		}
	}
	bItem := create(t, e, e.CookB, map[string]any{"kind": "role", "title": "B's job"})
	w := apitest.Do(t, e.H, "POST", "/api/evidence", map[string]any{"kind": "achievement", "title": "x", "parent_id": bItem.ID}, e.CookA)
	if w.Code != 400 {
		t.Fatalf("foreign parent_id: %d %s", w.Code, w.Body)
	}
	role := create(t, e, e.CookA, map[string]any{"kind": "role", "title": "Engineer at Acme"})
	child := create(t, e, e.CookA, map[string]any{"kind": "achievement", "title": "Shipped X", "parent_id": role.ID})
	if child.ParentID == nil || *child.ParentID != role.ID {
		t.Fatalf("parent not set: %+v", child)
	}
}

func TestEvidenceIsolation(t *testing.T) {
	e := setup(t)
	it := create(t, e, e.CookA, map[string]any{"kind": "skill", "title": "Go"})
	for _, m := range []string{"GET", "PATCH", "DELETE"} {
		var body any
		if m == "PATCH" {
			body = map[string]any{"title": "hacked"}
		}
		if w := apitest.Do(t, e.H, m, "/api/evidence/"+it.ID, body, e.CookB); w.Code != 404 {
			t.Errorf("B %s A's item: %d", m, w.Code)
		}
	}
	if got := list(t, e, e.CookB, ""); len(got) != 0 {
		t.Fatalf("B lists A's items: %v", got)
	}
	w := apitest.Do(t, e.H, "GET", "/api/evidence/"+it.ID, nil, e.CookA)
	var after evidence.Item
	json.Unmarshal(w.Body.Bytes(), &after)
	if after.Title != "Go" {
		t.Fatalf("A's item changed: %+v", after)
	}
}

func TestNULCharactersAre400(t *testing.T) {
	e := setup(t)
	for _, body := range []map[string]any{
		{"kind": "skill", "title": "a\u0000b"},
		{"kind": "skill", "title": "ok", "details": map[string]any{"x": "a\u0000"}},
	} {
		if w := apitest.Do(t, e.H, "POST", "/api/evidence", body, e.CookA); w.Code != 400 {
			t.Errorf("%q: %d %s", body, w.Code, w.Body)
		}
	}
	if w := apitest.Do(t, e.H, "GET", "/api/evidence?q=a%00b", nil, e.CookA); w.Code != 400 {
		t.Errorf("NUL in query: %d %s", w.Code, w.Body)
	}
}
