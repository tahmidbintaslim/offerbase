package tailor_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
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
	"github.com/offerbase/offerbase/internal/profile"
	"github.com/offerbase/offerbase/internal/tailor"
)

// provider is a fake Workers AI endpoint whose answer the test sets.
type provider struct {
	answer string
	calls  atomic.Int32
	lastIn atomic.Value
}

func (p *provider) start(t *testing.T) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.calls.Add(1)
		var body struct {
			Messages []struct{ Content string } `json:"messages"`
		}
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &body)
		if n := len(body.Messages); n > 0 {
			p.lastIn.Store(body.Messages[n-1].Content)
		}
		io.WriteString(w, `{"success":true,"result":{"response":`+p.answer+`}}`)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func setup(t *testing.T, p *provider, limit int) *modtest.Env {
	cfg := ai.Config{CFAccountID: "acct", CFToken: "cf-secret", DailyLimit: limit, CFBaseURL: p.start(t)}
	return modtest.Setup(t, func(pool *pgxpool.Pool, r *httpx.Router, req func(http.Handler) http.Handler) {
		js, es, ps := &jobs.Service{Pool: pool}, &evidence.Service{Pool: pool}, &profile.Service{Pool: pool}
		(&jobs.Handler{Svc: js}).Register(r, req)
		(&evidence.Handler{Svc: es}).Register(r, req)
		(&profile.Handler{Svc: ps}).Register(r, req)
		aiSvc := &ai.Service{Pool: pool, Jobs: js, Evidence: es, Cfg: cfg}
		(&tailor.Handler{Svc: &tailor.Service{Pool: pool, AI: aiSvc, Jobs: js, Evidence: es, Profile: ps}}).Register(r, req)
	})
}

func create(t *testing.T, e *modtest.Env, path string, body any, c *http.Cookie) string {
	t.Helper()
	w := apitest.Do(t, e.H, "POST", path, body, c)
	var out struct{ ID string }
	json.Unmarshal(w.Body.Bytes(), &out)
	if w.Code != 201 {
		t.Fatalf("POST %s: %d %s", path, w.Code, w.Body)
	}
	return out.ID
}

type fixture struct{ job, role, ach, skill, edu, unverified, foreign string }

func seed(t *testing.T, e *modtest.Env) fixture {
	if w := apitest.Do(t, e.H, "PUT", "/api/profile", map[string]any{"full_name": "Ada Lovelace", "headline": "Backend engineer",
		"location": "London", "links": []map[string]string{{"label": "Site", "url": "https://ada.example"}}}, e.CookA); w.Code != 200 {
		t.Fatalf("profile: %d %s", w.Code, w.Body)
	}
	return fixture{
		job: create(t, e, "/api/jobs", map[string]any{"company": "Globex", "title": "Senior Go Engineer",
			"description": "We are looking for a backend engineer with strong Go and Kubernetes skills to build our payments platform."}, e.CookA),
		role:       create(t, e, "/api/evidence", map[string]any{"kind": "role", "title": "Backend Engineer at Acme", "body": "Built payment APIs in Go serving 2 million users.", "verified": true}, e.CookA),
		ach:        create(t, e, "/api/evidence", map[string]any{"kind": "achievement", "title": "Cut p99 latency by 40%", "body": "Rewrote the Postgres query layer.", "verified": true}, e.CookA),
		skill:      create(t, e, "/api/evidence", map[string]any{"kind": "skill", "title": "Go", "verified": true}, e.CookA),
		edu:        create(t, e, "/api/evidence", map[string]any{"kind": "education", "title": "BSc Computer Science, University of Leeds", "verified": true}, e.CookA),
		unverified: create(t, e, "/api/evidence", map[string]any{"kind": "skill", "title": "Kubernetes", "body": "ran 50 clusters", "verified": false}, e.CookA),
		foreign:    create(t, e, "/api/evidence", map[string]any{"kind": "role", "title": "CTO at Initech", "body": "Grew revenue 300%", "verified": true}, e.CookB),
	}
}

func (f fixture) answer() string {
	return `{"summary":"Backend engineer who builds payment APIs in Go.",
	"experience":[
	 {"role_evidence_id":"` + f.role + `","bullets":[
	  {"text":"Built payment APIs in Go serving 2 million users","evidence_ids":["` + f.role + `"]},
	  {"text":"Cut p99 latency by 40% by rewriting the Postgres query layer","evidence_ids":["` + f.ach + `"]},
	  {"text":"Ran 50 Kubernetes clusters","evidence_ids":["` + f.unverified + `"]},
	  {"text":"Grew revenue 300%","evidence_ids":["` + f.foreign + `"]},
	  {"text":"Led the payments team at Stripe","evidence_ids":["` + f.role + `"]},
	  {"text":"Scaled the platform to 10 million users","evidence_ids":["` + f.role + `"]},
	  {"text":"","evidence_ids":["` + f.role + `"]}]},
	 {"role_evidence_id":"` + f.foreign + `","bullets":[{"text":"Managed 40 engineers","evidence_ids":["` + f.foreign + `"]}]}],
	"skills":["Go","Kubernetes","Postgres"],
	"education_evidence_ids":["` + f.edu + `","` + f.foreign + `"]}`
}

func tailorReq(t *testing.T, e *modtest.Env, job string, c *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	return apitest.Do(t, e.H, "POST", "/api/jobs/"+job+"/tailor", nil, c)
}

func decode(t *testing.T, w *httptest.ResponseRecorder) tailor.Tailored {
	t.Helper()
	var out tailor.Tailored
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %s: %v", w.Body, err)
	}
	return out
}

func TestTailorGroundsAndStores(t *testing.T) {
	p := &provider{}
	e := setup(t, p, 5)
	f := seed(t, e)
	p.answer = f.answer()
	w := tailorReq(t, e, f.job, e.CookA)
	if w.Code != 201 {
		t.Fatalf("tailor: %d %s", w.Code, w.Body)
	}
	tr := decode(t, w)
	c := tr.Content
	if tr.JobID != f.job || tr.Provider != "builtin" || tr.Model != ai.DefaultBuiltinModel || c.Summary == "" {
		t.Fatalf("tailored: %+v", tr)
	}
	if len(c.Experience) != 1 || c.Experience[0].Role == nil || c.Experience[0].Role.ID != f.role ||
		c.Experience[0].Role.Title != "Backend Engineer at Acme" || len(c.Experience[0].Bullets) != 2 {
		t.Fatalf("experience: %s", w.Body)
	}
	body := w.Body.String()
	for _, invented := range []string{"Kubernetes", "300", "Stripe", "10 million", "Initech", f.foreign, f.unverified, "40 engineers"} {
		if strings.Contains(body, invented) {
			t.Errorf("response contains ungrounded %q: %s", invented, body)
		}
	}
	if strings.Join(c.Skills, ",") != "Go,Postgres" || len(c.Education) != 1 || c.Education[0].ID != f.edu {
		t.Errorf("skills/education: %+v %+v", c.Skills, c.Education)
	}
	// 5 bullets + 1 role + the 1 foreign bullet + 1 skill + 1 education.
	if tr.Dropped != 9 {
		t.Errorf("dropped = %d, want 9", tr.Dropped)
	}
	in, _ := p.lastIn.Load().(string)
	if !strings.Contains(in, f.role+" | role | Backend Engineer at Acme | Built payment APIs") || !strings.Contains(in, "Ada Lovelace") ||
		!strings.Contains(in, "Backend engineer") || !strings.Contains(in, "Senior Go Engineer") ||
		strings.Contains(in, f.unverified) || strings.Contains(in, f.foreign) {
		t.Errorf("prompt must hold the job, profile and only A's verified evidence: %q", in)
	}

	// Stored as returned; listed for the job; isolated from B.
	if w := apitest.Do(t, e.H, "GET", "/api/tailored/"+tr.ID, nil, e.CookA); w.Code != 200 || decode(t, w).Content.Summary != c.Summary {
		t.Fatalf("get: %d %s", w.Code, w.Body)
	}
	tailorReq(t, e, f.job, e.CookA)
	var list []tailor.Tailored
	w = apitest.Do(t, e.H, "GET", "/api/jobs/"+f.job+"/tailored", nil, e.CookA)
	json.Unmarshal(w.Body.Bytes(), &list)
	if w.Code != 200 || len(list) != 2 || list[1].ID != tr.ID {
		t.Fatalf("list newest first: %d %s", w.Code, w.Body)
	}
	for _, r := range []struct{ method, path string }{
		{"GET", "/api/tailored/" + tr.ID}, {"PUT", "/api/tailored/" + tr.ID}, {"DELETE", "/api/tailored/" + tr.ID},
		{"GET", "/api/tailored/" + tr.ID + "/export?format=pdf"}, {"GET", "/api/jobs/" + f.job + "/tailored"},
		{"POST", "/api/jobs/" + f.job + "/tailor"}, {"GET", "/api/tailored/not-a-uuid"},
	} {
		if w := apitest.Do(t, e.H, r.method, r.path, map[string]any{"content": c}, e.CookB); w.Code != 404 {
			t.Errorf("B %s %s: %d %s", r.method, r.path, w.Code, w.Body)
		}
	}

	if w := apitest.Do(t, e.H, "DELETE", "/api/tailored/"+tr.ID, nil, e.CookA); w.Code != 204 {
		t.Fatalf("delete: %d", w.Code)
	}
	if w := apitest.Do(t, e.H, "GET", "/api/tailored/"+tr.ID, nil, e.CookA); w.Code != 404 {
		t.Fatalf("after delete: %d", w.Code)
	}
	// Deleting the job deletes its tailored resumes.
	if w := apitest.Do(t, e.H, "DELETE", "/api/jobs/"+f.job, nil, e.CookA); w.Code != 204 {
		t.Fatalf("delete job: %d", w.Code)
	}
	var n int
	e.Pool.QueryRow(context.Background(), "select count(*) from tailored_resumes where owner_id=$1", e.A.ID).Scan(&n)
	if n != 0 {
		t.Fatalf("tailored resumes left after job delete: %d", n)
	}
}

func TestTailorEdit(t *testing.T) {
	p := &provider{}
	e := setup(t, p, 5)
	f := seed(t, e)
	p.answer = f.answer()
	tr := decode(t, tailorReq(t, e, f.job, e.CookA))

	edit := map[string]any{"content": map[string]any{
		"summary": "My own words, 12 years in.",
		"experience": []map[string]any{
			{"role": map[string]string{"id": f.role, "title": "Backend Engineer, Acme"}, "bullets": []map[string]any{
				{"text": "A bullet I wrote myself", "evidence_ids": []string{f.role, f.foreign, f.unverified}},
				{"text": "  ", "evidence_ids": []string{}}}},
			{"role": map[string]string{"id": f.foreign, "title": "CTO at Initech"}, "bullets": []map[string]any{}},
		},
		"skills":    []string{"Go", "Leadership"},
		"education": []map[string]string{{"id": f.edu, "title": "BSc CS"}, {"id": f.foreign, "title": "Fake"}},
	}}
	w := apitest.Do(t, e.H, "PUT", "/api/tailored/"+tr.ID, edit, e.CookA)
	if w.Code != 200 {
		t.Fatalf("put: %d %s", w.Code, w.Body)
	}
	got := decode(t, apitest.Do(t, e.H, "GET", "/api/tailored/"+tr.ID, nil, e.CookA))
	c := got.Content
	if c.Summary != "My own words, 12 years in." || len(c.Experience) != 1 || c.Experience[0].Role.Title != "Backend Engineer, Acme" ||
		len(c.Experience[0].Bullets) != 1 || strings.Join(c.Experience[0].Bullets[0].EvidenceIDs, ",") != f.role ||
		strings.Join(c.Skills, ",") != "Go,Leadership" || len(c.Education) != 1 || c.Education[0].Title != "BSc CS" {
		t.Fatalf("round trip: %s", apitest.Do(t, e.H, "GET", "/api/tailored/"+tr.ID, nil, e.CookA).Body)
	}
	if got.Provider != "builtin" || got.Dropped != tr.Dropped || !got.UpdatedAt.After(got.CreatedAt) {
		t.Fatalf("edit must keep provenance: %+v", got)
	}
	for name, content := range map[string]map[string]any{
		"long bullet":  {"experience": []map[string]any{{"role": nil, "bullets": []map[string]any{{"text": strings.Repeat("a", 301), "evidence_ids": []string{}}}}}},
		"long summary": {"summary": strings.Repeat("a", 601)},
		"many skills":  {"skills": make([]string, 31)},
	} {
		if w := apitest.Do(t, e.H, "PUT", "/api/tailored/"+tr.ID, map[string]any{"content": content}, e.CookA); w.Code != 400 {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}
}

func TestTailorInputAndCap(t *testing.T) {
	p := &provider{answer: `{"summary":"","experience":[],"skills":[],"education_evidence_ids":[]}`}
	e := setup(t, p, 1)
	// No verified evidence yet.
	job := create(t, e, "/api/jobs", map[string]any{"company": "Globex", "title": "Engineer", "description": "Build things with Go."}, e.CookA)
	if w := tailorReq(t, e, job, e.CookA); w.Code != 400 || !strings.Contains(w.Body.String(), "verify some evidence") {
		t.Fatalf("no verified evidence: %d %s", w.Code, w.Body)
	}
	create(t, e, "/api/evidence", map[string]any{"kind": "skill", "title": "Go", "verified": true}, e.CookA)
	noDesc := create(t, e, "/api/jobs", map[string]any{"company": "Globex", "title": "Engineer"}, e.CookA)
	if w := tailorReq(t, e, noDesc, e.CookA); w.Code != 400 {
		t.Fatalf("no description: %d %s", w.Code, w.Body)
	}
	// Jobs saved before the English-only rule can still hold other languages.
	if _, err := e.Pool.Exec(context.Background(), "update jobs set description=$2 where id=$1", noDesc,
		"Wir suchen eine erfahrene Backend-Entwicklerin für unser Team in Berlin. Du arbeitest mit Go und entwickelst unsere Plattform weiter."); err != nil {
		t.Fatal(err)
	}
	if w := tailorReq(t, e, noDesc, e.CookA); w.Code != 422 {
		t.Fatalf("non-English job: %d %s", w.Code, w.Body)
	}
	if w := apitest.Do(t, e.H, "POST", "/api/jobs/"+job+"/tailor", nil, e.CookA); w.Code != 201 {
		t.Fatalf("first: %d %s", w.Code, w.Body)
	}
	if w := tailorReq(t, e, job, e.CookA); w.Code != 429 {
		t.Fatalf("over the daily cap: %d %s", w.Code, w.Body)
	}
	if n := p.calls.Load(); n != 1 {
		t.Fatalf("provider calls = %d, want 1 (rejected requests must not reach the provider)", n)
	}
	p.answer = `"not json"`
	r := httptest.NewRequest("POST", "/api/jobs/"+job+"/tailor", nil)
	r.Header.Set("X-Offerbase-Client", "test")
	r.Header.Set("X-AI-Provider", "openai") // no key
	r.AddCookie(e.CookA)
	w := httptest.NewRecorder()
	e.H.ServeHTTP(w, r)
	if w.Code != 400 {
		t.Fatalf("own provider without key: %d %s", w.Code, w.Body)
	}
}

func TestTailorExport(t *testing.T) {
	p := &provider{}
	e := setup(t, p, 5)
	f := seed(t, e)
	p.answer = f.answer()
	tr := decode(t, tailorReq(t, e, f.job, e.CookA))
	if w := apitest.Do(t, e.H, "GET", "/api/tailored/"+tr.ID+"/export?format=rtf", nil, e.CookA); w.Code != 400 {
		t.Fatalf("bad format: %d", w.Code)
	}

	w := apitest.Do(t, e.H, "GET", "/api/tailored/"+tr.ID+"/export?format=pdf", nil, e.CookA)
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/pdf" ||
		w.Header().Get("Content-Disposition") != `attachment; filename="Ada Lovelace - Senior Go Engineer.pdf"` ||
		!bytes.HasPrefix(w.Body.Bytes(), []byte("%PDF")) {
		t.Fatalf("pdf: %d %v", w.Code, w.Header())
	}

	w = apitest.Do(t, e.H, "GET", "/api/tailored/"+tr.ID+"/export?format=docx", nil, e.CookA)
	if w.Code != 200 || !strings.HasSuffix(w.Header().Get("Content-Disposition"), `Senior Go Engineer.docx"`) ||
		w.Header().Get("Content-Type") != "application/vnd.openxmlformats-officedocument.wordprocessingml.document" {
		t.Fatalf("docx: %d %v", w.Code, w.Header())
	}
	zr, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for _, zf := range zr.File {
		if zf.Name != "word/document.xml" {
			continue
		}
		rc, _ := zf.Open()
		doc, _ := io.ReadAll(rc)
		for _, want := range []string{"Ada Lovelace", "@example.com | London | https://ada.example", "• Built payment APIs in Go serving 2 million users",
			"Backend Engineer at Acme", "Go, Postgres", "University of Leeds"} {
			if !strings.Contains(string(doc), want) {
				t.Errorf("document.xml lacks %q", want)
			}
		}
		return
	}
	t.Fatal("no word/document.xml")
}

func TestUnreadableTailorIsNotCounted(t *testing.T) {
	p := &provider{answer: `"nope"`}
	e := setup(t, p, 1)
	f := seed(t, e)
	if w := tailorReq(t, e, f.job, e.CookA); w.Code != 502 {
		t.Fatalf("unreadable answer: %d %s", w.Code, w.Body)
	}
	p.answer = f.answer()
	if w := tailorReq(t, e, f.job, e.CookA); w.Code == 429 {
		t.Fatalf("an unreadable answer must not use the daily allowance: %d %s", w.Code, w.Body)
	}
}
