package review_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/ai"
	"github.com/offerbase/offerbase/internal/apitest"
	"github.com/offerbase/offerbase/internal/evidence"
	"github.com/offerbase/offerbase/internal/httpx"
	"github.com/offerbase/offerbase/internal/jobs"
	"github.com/offerbase/offerbase/internal/modtest"
	"github.com/offerbase/offerbase/internal/resumes"
	"github.com/offerbase/offerbase/internal/review"
)

// fakeAI is a Workers AI-shaped endpoint returning answer (a JSON string literal).
type fakeAI struct {
	answer string
	calls  atomic.Int32
}

func (p *fakeAI) start(t *testing.T) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.calls.Add(1)
		io.WriteString(w, `{"success":true,"result":{"response":`+p.answer+`}}`)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func setup(t *testing.T, cfg ai.Config) *modtest.Env {
	return modtest.Setup(t, func(pool *pgxpool.Pool, r *httpx.Router, req func(http.Handler) http.Handler) {
		es := &evidence.Service{Pool: pool}
		js := &jobs.Service{Pool: pool}
		as := &ai.Service{Pool: pool, Jobs: js, Evidence: es, Cfg: cfg}
		rs := &resumes.Service{Pool: pool, Evidence: es, AI: as}
		(&jobs.Handler{Svc: js}).Register(r, req)
		(&resumes.Handler{Svc: rs}).Register(r, req)
		(&review.Handler{Svc: &review.Service{Resumes: rs, Jobs: js, AI: as}}).Register(r, req)
	})
}

func fixture(t *testing.T, name string) string {
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func create(t *testing.T, e *modtest.Env, path string, body any, c *http.Cookie) string {
	t.Helper()
	w := apitest.Do(t, e.H, "POST", path, body, c)
	var out struct{ ID string }
	if json.Unmarshal(w.Body.Bytes(), &out); w.Code != 201 || out.ID == "" {
		t.Fatalf("create %s: %d %s", path, w.Code, w.Body)
	}
	return out.ID
}

func check(t *testing.T, e *modtest.Env, id string, c *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	return apitest.Do(t, e.H, "POST", "/api/resumes/"+id+"/check", nil, c)
}

func TestCheck(t *testing.T) {
	p := &fakeAI{}
	e := setup(t, ai.Config{CFAccountID: "a", CFToken: "t", DailyLimit: 1, CFBaseURL: p.start(t)})
	text := "Ada Example\nExperience\nI was responsible for the payments API.\nWe cut checkout   latency by 40% for customers.\nImproved page load time."
	id := create(t, e, "/api/resumes", map[string]string{"name": "Main", "text": text}, e.CookA)
	sugg, _ := json.Marshal(map[string]any{"suggestions": []map[string]string{
		{"kind": "verb", "original": "I was responsible for the payments API.", "suggestion": "Owned the payments API.", "reason": "Stronger verb, no pronoun."},
		{"kind": "pronoun", "original": "We cut checkout latency by 40%", "suggestion": "Cut checkout latency by 40%", "reason": strings.Repeat("r", 400)},
		{"kind": "quantify", "original": "Improved page load time.", "suggestion": "Improved page load time (add by how much, e.g. the percentage).", "reason": "Show impact."},
		{"kind": "quantify", "original": "Improved page load time.", "suggestion": "Improved page load time by 50%.", "reason": "invented number"},
		{"kind": "clarity", "original": "We cut checkout latency by 40% for customers.", "suggestion": "Cut checkout latency by 40% for 2 million customers.", "reason": "invented number"},
		{"kind": "verb", "original": "I led the Kubernetes migration.", "suggestion": "Led the Kubernetes migration.", "reason": "not in the resume"},
		{"kind": "verb", "original": "I was responsible for the payments API.", "suggestion": "Owned the payments API.", "reason": "duplicate"},
		{"kind": "style", "original": "Ada Example", "suggestion": "ADA EXAMPLE", "reason": "unknown kind"},
		{"kind": "grammar", "original": "Ada Example", "suggestion": "Ada Example", "reason": "no change"},
	}})
	answer, _ := json.Marshal(string(sugg)) // Workers AI returns the model text as a JSON string
	p.answer = string(answer)

	w := check(t, e, id, e.CookA)
	var out review.CheckResult
	json.Unmarshal(w.Body.Bytes(), &out)
	if w.Code != 200 || out.CheckedLines != 5 || len(out.Suggestions) != 3 {
		t.Fatalf("check: %d %s", w.Code, w.Body)
	}
	if s := out.Suggestions[1]; s.Original != "We cut checkout latency by 40%" || len([]rune(s.Reason)) != 301 {
		t.Errorf("whitespace-normalized match / trimmed reason: %+v", s)
	}
	if s := out.Suggestions[2]; s.Kind != "quantify" || strings.Contains(s.Suggestion, "50") {
		t.Errorf("quantify: %+v", s)
	}

	if w := check(t, e, id, e.CookA); w.Code != 429 {
		t.Fatalf("builtin cap must count check: %d %s", w.Code, w.Body)
	}
	if w := check(t, e, id, e.CookB); w.Code != 404 {
		t.Fatalf("other owner: %d %s", w.Code, w.Body)
	}
	if n := p.calls.Load(); n != 1 {
		t.Fatalf("provider calls %d, want 1", n)
	}
	r := httptest.NewRequest("POST", "/api/resumes/"+id+"/check", nil)
	r.Header.Set("X-Offerbase-Client", "test")
	r.Header.Set("X-AI-Provider", "openai")
	r.AddCookie(e.CookA)
	rec := httptest.NewRecorder()
	e.H.ServeHTTP(rec, r)
	if rec.Code != 400 {
		t.Fatalf("BYO without key: %d %s", rec.Code, rec.Body)
	}
}

func TestGroundSuggestionsCap(t *testing.T) {
	in := make([]review.Suggestion, 80)
	for i := range in {
		in[i] = review.Suggestion{Kind: "grammar", Original: "teh", Suggestion: "the" + strings.Repeat(" the", i), Reason: "typo"}
	}
	if got := review.GroundSuggestions(in, "I fixed teh bug"); len(got) != 50 {
		t.Fatalf("cap: %d", len(got))
	}
}

func TestATS(t *testing.T) {
	e := setup(t, ai.Config{})
	job := create(t, e, "/api/jobs", map[string]string{"company": "Acme", "title": "Senior Backend Engineer (Go)",
		"description": fixture(t, "posting.txt")}, e.CookA)
	strong := create(t, e, "/api/resumes", map[string]string{"name": "Strong", "text": fixture(t, "strong.txt")}, e.CookA)
	weak := create(t, e, "/api/resumes", map[string]string{"name": "Weak", "text": fixture(t, "weak.txt")}, e.CookA)

	score := func(resume string) review.ATS {
		w := apitest.Do(t, e.H, "GET", "/api/jobs/"+job+"/ats?resume_id="+resume, nil, e.CookA)
		var out review.ATS
		if json.Unmarshal(w.Body.Bytes(), &out); w.Code != 200 || len(out.Checks) != 6 {
			t.Fatalf("ats: %d %s", w.Code, w.Body)
		}
		return out
	}
	if s, w := score(strong), score(weak); s.Score < 85 || w.Score > 30 {
		t.Fatalf("strong %d weak %d", s.Score, w.Score)
	}

	bJob := create(t, e, "/api/jobs", map[string]string{"company": "B", "title": "Engineer", "description": "Go"}, e.CookB)
	bResume := create(t, e, "/api/resumes", map[string]string{"name": "B", "text": fixture(t, "weak.txt")}, e.CookB)
	for name, path := range map[string]string{
		"B with A's job":      "/api/jobs/" + job + "/ats?resume_id=" + bResume,
		"B with A's resume":   "/api/jobs/" + bJob + "/ats?resume_id=" + strong,
		"A with B's resume":   "/api/jobs/" + job + "/ats?resume_id=" + bResume,
		"A with B's job":      "/api/jobs/" + bJob + "/ats?resume_id=" + strong,
		"missing resume_id":   "/api/jobs/" + job + "/ats",
		"malformed resume_id": "/api/jobs/" + job + "/ats?resume_id=nope",
	} {
		c := e.CookA
		if strings.HasPrefix(name, "B") {
			c = e.CookB
		}
		if w := apitest.Do(t, e.H, "GET", path, nil, c); w.Code != 404 {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}

	// Imports reject other languages, so plant a German job directly to reach the scorer's own guard.
	var deJob string
	german := "Wir suchen eine erfahrene Softwareentwicklerin für unser Team in München. Du arbeitest mit Go und PostgreSQL " +
		"und entwickelst neue Funktionen für unsere Kunden. Erfahrung mit Kubernetes ist von Vorteil."
	if err := e.Pool.QueryRow(context.Background(), `insert into jobs(owner_id, company, title, description)
		values($1, 'Firma', 'Softwareentwicklerin', $2) returning id`, e.A.ID, german).Scan(&deJob); err != nil {
		t.Fatal(err)
	}
	if w := apitest.Do(t, e.H, "GET", "/api/jobs/"+deJob+"/ats?resume_id="+strong, nil, e.CookA); w.Code != 422 {
		t.Fatalf("german job: %d %s", w.Code, w.Body)
	}
}

func TestCheckText(t *testing.T) {
	p := &fakeAI{}
	e := setup(t, ai.Config{CFAccountID: "a", CFToken: "t", DailyLimit: 5, CFBaseURL: p.start(t)})
	draft := "Summary\nBackend engineer who was responsible for the payments API and the checkout service for customers."
	sugg, _ := json.Marshal(map[string]any{"suggestions": []map[string]string{
		{"kind": "verb", "original": "who was responsible for the payments API", "suggestion": "who owned the payments API", "reason": "Stronger verb."},
		{"kind": "quantify", "original": "the checkout service", "suggestion": "the checkout service used by 3 million people", "reason": "invented"},
	}})
	answer, _ := json.Marshal(string(sugg))
	p.answer = string(answer)
	post := func(body any) *httptest.ResponseRecorder {
		return apitest.Do(t, e.H, "POST", "/api/check", body, e.CookA)
	}
	w := post(map[string]string{"text": draft})
	var out review.CheckResult
	json.Unmarshal(w.Body.Bytes(), &out)
	if w.Code != 200 || len(out.Suggestions) != 1 || out.Suggestions[0].Suggestion != "who owned the payments API" {
		t.Fatalf("check text: %d %s", w.Code, w.Body)
	}
	if w := post(map[string]string{"text": ""}); w.Code != 400 {
		t.Fatalf("empty: %d", w.Code)
	}
	german := "Wir suchen einen erfahrenen Backend-Entwickler für unser Zahlungsteam. Du entwirfst APIs und betreust zwei Entwickler im Team."
	if w := post(map[string]string{"text": german}); w.Code != 422 {
		t.Fatalf("german: %d", w.Code)
	}
	if w := apitest.Do(t, e.H, "POST", "/api/check", map[string]string{"text": draft}, nil); w.Code != 401 {
		t.Fatalf("signed out: %d", w.Code)
	}
}

func TestUnreadableCheckIsNotCounted(t *testing.T) {
	p := &fakeAI{answer: `"nope"`}
	e := setup(t, ai.Config{CFAccountID: "a", CFToken: "t", DailyLimit: 1, CFBaseURL: p.start(t)})
	id := create(t, e, "/api/resumes", map[string]string{"name": "Main", "text": "Ada Example\nOwned the payments API."}, e.CookA)
	if w := check(t, e, id, e.CookA); w.Code != 502 {
		t.Fatalf("unreadable answer: %d %s", w.Code, w.Body)
	}
	p.answer = `"{\"suggestions\":[]}"`
	if w := check(t, e, id, e.CookA); w.Code != 200 {
		t.Fatalf("an unreadable answer must not use the daily allowance: %d %s", w.Code, w.Body)
	}
}
