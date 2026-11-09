package profile_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/apitest"
	"github.com/offerbase/offerbase/internal/httpx"
	"github.com/offerbase/offerbase/internal/modtest"
	"github.com/offerbase/offerbase/internal/profile"
)

func setup(t *testing.T) *modtest.Env {
	return modtest.Setup(t, func(pool *pgxpool.Pool, r *httpx.Router, req func(http.Handler) http.Handler) {
		(&profile.Handler{Svc: &profile.Service{Pool: pool}}).Register(r, req)
	})
}

func TestProfilePutGet(t *testing.T) {
	e := setup(t)
	w := apitest.Do(t, e.H, "GET", "/api/profile", nil, e.CookA)
	var p profile.Profile
	json.Unmarshal(w.Body.Bytes(), &p)
	if w.Code != 200 || p.FullName != "" || p.Links == nil {
		t.Fatalf("empty profile: %d %s", w.Code, w.Body)
	}
	in := profile.Profile{FullName: "Ada Lovelace", Headline: "Backend engineer", Location: "Remote",
		Summary: "Builds things.", Links: []profile.Link{{Label: "GitHub", URL: "https://github.com/ada"}}}
	if w := apitest.Do(t, e.H, "PUT", "/api/profile", in, e.CookA); w.Code != 200 {
		t.Fatalf("put: %d %s", w.Code, w.Body)
	}
	w = apitest.Do(t, e.H, "GET", "/api/profile", nil, e.CookA)
	json.Unmarshal(w.Body.Bytes(), &p)
	if p.FullName != "Ada Lovelace" || len(p.Links) != 1 || p.Links[0].URL != "https://github.com/ada" {
		t.Fatalf("got %+v", p)
	}
	w = apitest.Do(t, e.H, "GET", "/api/profile", nil, e.CookB)
	json.Unmarshal(w.Body.Bytes(), &p)
	if p.FullName != "" {
		t.Fatalf("user B sees A's profile: %+v", p)
	}
	bad := profile.Profile{Links: []profile.Link{{Label: "x", URL: "javascript:alert(1)"}}}
	if w := apitest.Do(t, e.H, "PUT", "/api/profile", bad, e.CookA); w.Code != 400 {
		t.Fatalf("bad link url: %d", w.Code)
	}
	if w := apitest.Do(t, e.H, "GET", "/api/profile", nil, nil); w.Code != 401 {
		t.Fatalf("unauthenticated: %d", w.Code)
	}
}
