package webui

import (
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestSPAFallback(t *testing.T) {
	h := Handler(fstest.MapFS{
		"index.html":  {Data: []byte("<html>app</html>")},
		"assets/a.js": {Data: []byte("console.log(1)")},
	}, CSP)
	get := func(path string) (int, string, string) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w.Code, w.Body.String(), w.Header().Get("Content-Type")
	}
	if code, body, _ := get("/"); code != 200 || !strings.Contains(body, "app") {
		t.Fatalf("/: %d %q", code, body)
	}
	if code, body, _ := get("/assets/a.js"); code != 200 || !strings.Contains(body, "console.log") {
		t.Fatalf("asset: %d %q", code, body)
	}
	if code, body, _ := get("/jobs/123"); code != 200 || !strings.Contains(body, "app") {
		t.Fatalf("deep link: %d %q", code, body)
	}
	if code, body, ct := get("/api/nope"); code != 404 || strings.TrimSpace(body) != `{"error":"not found"}` || ct != "application/json" {
		t.Fatalf("/api/nope: %d %q %q", code, body, ct)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "default-src 'self'") {
		t.Fatalf("missing CSP: %v", w.Header())
	}
}

func TestNoUIBuilt(t *testing.T) {
	w := httptest.NewRecorder()
	Handler(fstest.MapFS{".gitkeep": {}}, CSP).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 404 {
		t.Fatalf("no index.html: %d", w.Code)
	}
}
