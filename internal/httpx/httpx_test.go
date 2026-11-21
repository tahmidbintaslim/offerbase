package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/offerbase/offerbase/internal/apperr"
	"github.com/offerbase/offerbase/internal/httpx"
)

type payload struct {
	Name string `json:"name"`
}

func decodeStatus(body string) (int, string) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/", strings.NewReader(body))
	var p payload
	if err := httpx.Decode(w, r, &p); err != nil {
		httpx.Fail(w, r, err)
		return w.Code, w.Body.String()
	}
	return 200, ""
}

func TestDecode(t *testing.T) {
	if code, _ := decodeStatus(`{"name":"ok"}`); code != 200 {
		t.Fatalf("valid body: %d", code)
	}
	if code, body := decodeStatus(`{"name":"ok","extra":1}`); code != 400 || !strings.Contains(body, `"error"`) {
		t.Fatalf("unknown field: %d %s", code, body)
	}
	if code, _ := decodeStatus(`{"name":`); code != 400 {
		t.Fatalf("malformed: %d", code)
	}
	if code, _ := decodeStatus(``); code != 400 {
		t.Fatalf("empty: %d", code)
	}
	big := `{"name":"` + strings.Repeat("a", 2<<20) + `"}`
	if code, _ := decodeStatus(big); code != 413 {
		t.Fatalf("2 MiB body: %d, want 413", code)
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	var p payload
	_ = p
	httpx.Fail(w, r, apperr.Invalid("bad thing"))
	if w.Code != 400 || strings.TrimSpace(w.Body.String()) != `{"error":"bad thing"}` {
		t.Fatalf("Invalid: %d %s", w.Code, w.Body.String())
	}
}

func TestRequireClientHeader(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	h := httpx.RequireClientHeader(ok)
	for _, tc := range []struct {
		method, header string
		want           int
	}{
		{"POST", "", 403}, {"DELETE", "", 403}, {"PATCH", "", 403}, {"PUT", "", 403},
		{"POST", "web", 204}, {"GET", "", 204},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(tc.method, "/api/x", nil)
		if tc.header != "" {
			r.Header.Set("X-Offerbase-Client", tc.header)
		}
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("%s header=%q: %d, want %d", tc.method, tc.header, w.Code, tc.want)
		}
	}
}

func TestRouterRecordsPatterns(t *testing.T) {
	r := httpx.NewRouter()
	r.Handle("GET /api/a/{id}", http.NotFoundHandler())
	if len(r.Patterns) != 1 || r.Patterns[0] != "GET /api/a/{id}" {
		t.Fatalf("patterns = %v", r.Patterns)
	}
}
