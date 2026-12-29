package jobimport_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/apitest"
	"github.com/offerbase/offerbase/internal/httpx"
	"github.com/offerbase/offerbase/internal/jobimport"
	"github.com/offerbase/offerbase/internal/jobs"
	"github.com/offerbase/offerbase/internal/lang"
	"github.com/offerbase/offerbase/internal/modtest"
)

const english = `<p>We are looking for a backend engineer to join our team. You will build and run the services that
power our product, work with the team on design, and help us grow. Experience with Go and Postgres is a plus.</p>
<ul><li>Design APIs</li><li>Own reliability</li></ul>`

const german = `<p>Wir suchen eine erfahrene Softwareentwicklerin oder einen erfahrenen Softwareentwickler für unser
Team in Berlin. Sie entwickeln und betreiben die Dienste, die unser Produkt antreiben, und arbeiten eng mit
Produkt und Design zusammen. Kenntnisse in Go und Postgres sind von Vorteil.</p>`

// fakeATS serves Greenhouse and Lever API responses; hits counts requests.
func fakeATS(t *testing.T, hits *atomic.Int32) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch r.URL.Path {
		case "/v1/boards/acme/jobs/123":
			json.NewEncoder(w).Encode(map[string]any{"title": "Backend Engineer", "company_name": "Acme",
				"location": map[string]any{"name": "Remote, US"}, "content": strings.NewReplacer("<", "&lt;", ">", "&gt;").Replace(english),
				"application_deadline": "2027-03-01T00:00:00Z",
				"pay_input_ranges":     []any{map[string]any{"min_cents": 15000000, "max_cents": 20000000, "currency_type": "USD", "title": "US"}}})
		case "/v1/boards/acme/jobs/999":
			json.NewEncoder(w).Encode(map[string]any{"title": "Entwickler", "company_name": "Acme", "content": german})
		case "/v0/postings/leverco/abc-123":
			json.NewEncoder(w).Encode(map[string]any{"text": "Platform Engineer", "description": english,
				"categories":  map[string]any{"location": "London"},
				"lists":       []any{map[string]any{"text": "Requirements", "content": "<li>5 years of Go</li><li>Kubernetes</li>"}},
				"salaryRange": map[string]any{"min": 90000, "max": 120000, "currency": "GBP", "interval": "per-year-salary"}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func setup(t *testing.T) (*modtest.Env, *atomic.Int32) {
	hits := &atomic.Int32{}
	srv := fakeATS(t, hits)
	e := modtest.Setup(t, func(pool *pgxpool.Pool, r *httpx.Router, req func(http.Handler) http.Handler) {
		imp := &jobimport.Importer{Jobs: &jobs.Service{Pool: pool},
			Client:        jobimport.NewClient(func(string) error { return nil }), // httptest listens on loopback
			GreenhouseAPI: srv.URL, LeverAPI: srv.URL}
		(&jobimport.Handler{Imp: imp}).Register(r, req)
		(&jobs.Handler{Svc: imp.Jobs}).Register(r, req)
	})
	return e, hits
}

func TestImportGreenhouse(t *testing.T) {
	e, _ := setup(t)
	u := "https://job-boards.greenhouse.io/acme/jobs/123?gh_src=x"
	w := apitest.Do(t, e.H, "POST", "/api/jobs/import", map[string]any{"url": u}, e.CookA)
	var j jobs.Job
	json.Unmarshal(w.Body.Bytes(), &j)
	if w.Code != 201 || j.Title != "Backend Engineer" || j.Company != "Acme" || j.Location != "Remote, US" || j.URL != u ||
		j.Source != "ats" || *j.SalaryMin != 150000 || *j.SalaryMax != 200000 || j.SalaryCurrency != "USD" ||
		*j.Deadline != "2027-03-01" || !strings.Contains(j.Description, "\n\n• Design APIs\n• Own reliability") {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	// Same URL again: the existing job with 200.
	w = apitest.Do(t, e.H, "POST", "/api/jobs/import", map[string]any{"url": u}, e.CookA)
	var again jobs.Job
	json.Unmarshal(w.Body.Bytes(), &again)
	if w.Code != 200 || again.ID != j.ID {
		t.Fatalf("dedupe: %d %s", w.Code, w.Body)
	}
	// Another user importing the same URL gets their own job; A's job stays invisible to B.
	w = apitest.Do(t, e.H, "POST", "/api/jobs/import", map[string]any{"url": u}, e.CookB)
	var b jobs.Job
	json.Unmarshal(w.Body.Bytes(), &b)
	if w.Code != 201 || b.ID == j.ID {
		t.Fatalf("B import: %d %s", w.Code, w.Body)
	}
	if w := apitest.Do(t, e.H, "GET", "/api/jobs/"+j.ID, nil, e.CookB); w.Code != 404 {
		t.Fatalf("B sees A's job: %d", w.Code)
	}
	var listA []jobs.Job
	json.Unmarshal(apitest.Do(t, e.H, "GET", "/api/jobs", nil, e.CookA).Body.Bytes(), &listA)
	if len(listA) != 1 || listA[0].ID != j.ID {
		t.Fatalf("A's list: %+v", listA)
	}
}

// Companies embed Greenhouse on their own site as ?gh_jid=<id>; the page itself is only a shell.
func TestImportGreenhouseEmbed(t *testing.T) {
	e, _ := setup(t)
	w := apitest.Do(t, e.H, "POST", "/api/jobs/import", map[string]any{"url": "https://www.acme.com/jobs/search?gh_jid=123"}, e.CookA)
	var j jobs.Job
	json.Unmarshal(w.Body.Bytes(), &j)
	if w.Code != 201 || j.Title != "Backend Engineer" || j.Source != "ats" {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestImportLever(t *testing.T) {
	e, _ := setup(t)
	w := apitest.Do(t, e.H, "POST", "/api/jobs/import", map[string]any{"url": "https://jobs.lever.co/leverco/abc-123"}, e.CookA)
	var j jobs.Job
	json.Unmarshal(w.Body.Bytes(), &j)
	if w.Code != 201 || j.Title != "Platform Engineer" || j.Company != "Leverco" || j.Location != "London" ||
		j.SalaryCurrency != "GBP" || *j.SalaryMin != 90000 || *j.SalaryMax != 120000 || j.Deadline != nil ||
		!strings.Contains(j.Description, "Requirements\n\n• 5 years of Go\n• Kubernetes") {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestImportErrors(t *testing.T) {
	e, hits := setup(t)
	errMsg := func(w *httptest.ResponseRecorder) string {
		var m map[string]string
		json.Unmarshal(w.Body.Bytes(), &m)
		return m["error"]
	}
	for _, c := range []struct {
		url    string
		status int
		msg    string
	}{
		{"javascript:alert(1)", 400, ""},
		{"ftp://example.com/job", 400, ""},
		{"https://example.com:8080/job", 400, ""},
		{"https://user:pw@example.com/job", 400, ""},
		{"", 400, ""},
		{"https://www.linkedin.com/jobs/view/123", 422, "This site doesn't allow automated reading. Save it with the Save to Offerbase browser extension, or copy the description and paste it instead."},
		{"https://uk.indeed.com/viewjob?jk=1", 422, "This site doesn't allow automated reading"},
		{"https://www.glassdoor.com/job-listing/x", 422, "This site doesn't allow automated reading"},
		{"https://boards.greenhouse.io/acme/jobs/999", 422, lang.Message},
		{"https://boards.greenhouse.io/acme/jobs/404", 502, "That posting isn't there any more (HTTP 404)"},
	} {
		before := hits.Load()
		w := apitest.Do(t, e.H, "POST", "/api/jobs/import", map[string]any{"url": c.url}, e.CookA)
		if w.Code != c.status || !strings.HasPrefix(errMsg(w), c.msg) {
			t.Errorf("%s: %d %s", c.url, w.Code, w.Body)
		}
		if c.status == 400 && hits.Load() != before {
			t.Errorf("%s: fetched", c.url)
		}
	}
	// Deny-listed sites are refused before any request is made.
	noFetch := &jobimport.Importer{Jobs: &jobs.Service{Pool: e.Pool}, Client: &http.Client{Transport: roundTrip(
		func(r *http.Request) (*http.Response, error) {
			t.Errorf("fetched %s", r.URL)
			return nil, http.ErrHandlerTimeout
		})}}
	if _, _, err := noFetch.Import(t.Context(), e.A.ID, "https://www.linkedin.com/jobs/view/123"); err == nil {
		t.Fatal("linkedin imported")
	}
	// Default client: the fetch never reaches loopback.
	imp := &jobimport.Importer{Jobs: &jobs.Service{Pool: e.Pool}}
	if _, _, err := imp.Import(t.Context(), e.A.ID, "http://127.0.0.1/job"); err == nil || !strings.Contains(err.Error(), "can't be fetched") {
		t.Fatalf("loopback: %v", err)
	}
	if w := apitest.Do(t, e.H, "GET", "/api/jobs", nil, e.CookA); w.Body.String() != "[]\n" {
		t.Fatalf("errors created jobs: %s", w.Body)
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
