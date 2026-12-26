package ai_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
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
)

// provider is a fake AI endpoint (Workers AI and Anthropic shapes) whose answer the test sets.
type provider struct {
	answer         string // the model JSON the fake returns
	verdict        string // answer to the verify step; empty simulates omitted verdicts
	verifierStatus int
	calls          atomic.Int32
	lastIn         atomic.Value // user prompt of the last non-verify call
}

func (p *provider) start(t *testing.T) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			System   string                     `json:"system"`
			Messages []struct{ Content string } `json:"messages"`
		}
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &body)
		answer := p.answer
		if n := len(body.Messages); n > 0 && (strings.HasPrefix(body.Messages[0].Content, "You check claimed") || strings.HasPrefix(body.System, "You check claimed")) {
			if p.verifierStatus != 0 {
				w.WriteHeader(p.verifierStatus)
				return
			}
			answer = p.verdict
			if answer == "" {
				answer = `{"verdicts":[]}`
			}
			if !strings.HasSuffix(r.URL.Path, "/v1/messages") {
				answer = strconv.Quote(answer)
			}
		} else {
			p.calls.Add(1)
			if n > 0 {
				p.lastIn.Store(body.Messages[n-1].Content)
			}
		}
		if strings.HasSuffix(r.URL.Path, "/v1/messages") {
			json.NewEncoder(w).Encode(map[string]any{"content": []map[string]string{{"type": "text", "text": answer}}})
			return
		}
		io.WriteString(w, `{"success":true,"result":{"response":`+answer+`}}`)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func setup(t *testing.T, cfg ai.Config) *modtest.Env {
	return modtest.Setup(t, func(pool *pgxpool.Pool, r *httpx.Router, req func(http.Handler) http.Handler) {
		js, es := &jobs.Service{Pool: pool}, &evidence.Service{Pool: pool}
		(&jobs.Handler{Svc: js}).Register(r, req)
		(&evidence.Handler{Svc: es}).Register(r, req)
		(&ai.Handler{Svc: &ai.Service{Pool: pool, Jobs: js, Evidence: es, Cfg: cfg}}).Register(r, req)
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

func match(t *testing.T, e *modtest.Env, job string, c *http.Cookie, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("POST", "/api/jobs/"+job+"/match", &bytes.Buffer{})
	r.Header.Set("X-Offerbase-Client", "test")
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	r.AddCookie(c)
	w := httptest.NewRecorder()
	e.H.ServeHTTP(w, r)
	return w
}

type fixture struct{ job, goID, sql, unverified, foreign string }

// seed gives A a job and two verified + one unverified evidence items, and B one verified item.
func seed(t *testing.T, e *modtest.Env) fixture {
	return fixture{
		job:        create(t, e, "/api/jobs", map[string]any{"company": "Acme", "title": "Backend Eng", "description": "Go, SQL, Kubernetes"}, e.CookA),
		goID:       create(t, e, "/api/evidence", map[string]any{"kind": "skill", "title": "Go", "body": "5 years", "verified": true}, e.CookA),
		sql:        create(t, e, "/api/evidence", map[string]any{"kind": "skill", "title": "SQL", "verified": true}, e.CookA),
		unverified: create(t, e, "/api/evidence", map[string]any{"kind": "skill", "title": "Kubernetes", "verified": false}, e.CookA),
		foreign:    create(t, e, "/api/evidence", map[string]any{"kind": "skill", "title": "Rust", "verified": true}, e.CookB),
	}
}

func builtin(url string, limit int) ai.Config {
	return ai.Config{CFAccountID: "acct", CFToken: "cf-secret", DailyLimit: limit, CFBaseURL: url, AnthropicBaseURL: url}
}

func TestMatchGroundsAnswer(t *testing.T) {
	p := &provider{}
	e := setup(t, builtin(p.start(t), 5))
	f := seed(t, e)
	p.verdict = `{"verdicts":[{"pair":2,"supported":true},{"pair":1,"supported":true}]}`
	p.answer = `{"summary":"Untrusted summary claiming Kubernetes","requirements":[
		{"text":"Go","must_have":true,"evidence_ids":["` + f.goID + `","` + f.goID + `","` + f.foreign + `"]},
		{"text":"SQL","must_have":true,"evidence_ids":["` + f.sql + `"]},
		{"text":"Kubernetes","must_have":false,"evidence_ids":["` + f.unverified + `","not-an-id"]}]}`
	w := match(t, e, f.job, e.CookA, nil)
	var m ai.Match
	json.Unmarshal(w.Body.Bytes(), &m)
	if w.Code != 200 || m.Score != 80 || m.Provider != "builtin" || m.Model != ai.DefaultBuiltinModel || len(m.Requirements) != 3 ||
		strings.Join(m.Requirements[0].EvidenceIDs, ",") != f.goID || len(m.Requirements[2].EvidenceIDs) != 0 ||
		m.Summary != "Evidence links checked for 2 of 3 job requirements." {
		t.Fatalf("match: %d %s", w.Code, w.Body)
	}
	in, _ := p.lastIn.Load().(string)
	if !strings.Contains(in, f.goID+" | skill | Go | 5 years") || strings.Contains(in, f.unverified) || strings.Contains(in, f.foreign) ||
		!strings.Contains(in, "Go, SQL, Kubernetes") {
		t.Fatalf("prompt must list only A's verified evidence: %q", in)
	}

	// The verify step rejects the Go link: Go becomes a gap and the score drops.
	p.verdict = `{"verdicts":[{"pair":1,"supported":false},{"pair":2,"supported":true}]}`
	w = match(t, e, f.job, e.CookA, nil)
	json.Unmarshal(w.Body.Bytes(), &m)
	if w.Code != 200 || len(m.Requirements[0].EvidenceIDs) != 0 || len(m.Requirements[1].EvidenceIDs) != 1 || m.Score != 40 ||
		m.Summary != "Evidence links checked for 1 of 3 job requirements." {
		t.Fatalf("verify step: %d %s", w.Code, w.Body)
	}
	p.verdict = ""

	p.answer = `"I think you are a great fit!"`
	if w := match(t, e, f.job, e.CookA, nil); w.Code != 502 || !strings.Contains(w.Body.String(), "unreadable") {
		t.Fatalf("malformed: %d %s", w.Code, w.Body)
	}
}

func TestMatchDoesNotReturnTentativeLinks(t *testing.T) {
	p := &provider{}
	e := setup(t, builtin(p.start(t), 1))
	f := seed(t, e)
	p.answer = `{"summary":"Both requirements are backed","requirements":[
		{"text":"Enterprise sales","must_have":true,"evidence_ids":["` + f.goID + `"]},
		{"text":"SQL","must_have":true,"evidence_ids":["` + f.sql + `"]}]}`
	cases := []struct {
		name    string
		verdict string
		status  int
	}{
		{"provider failure", "", http.StatusBadGateway},
		{"malformed JSON", "This is not JSON", 0},
		{"missing verdict list", `{}`, 0},
		{"empty list", `{"verdicts":[]}`, 0},
		{"missing pair", `{"verdicts":[{"pair":1,"supported":true}]}`, 0},
		{"missing answer", `{"verdicts":[{"pair":1},{"pair":2,"supported":true}]}`, 0},
		{"null answer", `{"verdicts":[{"pair":1,"supported":null},{"pair":2,"supported":true}]}`, 0},
		{"duplicate pair", `{"verdicts":[{"pair":1,"supported":true},{"pair":1,"supported":false}]}`, 0},
		{"out of range", `{"verdicts":[{"pair":1,"supported":true},{"pair":3,"supported":true}]}`, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p.verdict, p.verifierStatus = tc.verdict, tc.status
			w := match(t, e, f.job, e.CookA, nil)
			if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "Please try again.") ||
				strings.Contains(w.Body.String(), `"score"`) || strings.Contains(w.Body.String(), f.goID) {
				t.Fatalf("expected retryable failure without match data: %d %s", w.Code, w.Body)
			}
		})
	}
	// A failed verifier did not use the one daily action. A complete reply keeps only SQL.
	p.verdict = `{"verdicts":[{"pair":1,"supported":false},{"pair":2,"supported":true}]}`
	p.verifierStatus = 0
	w := match(t, e, f.job, e.CookA, nil)
	var m ai.Match
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &m) != nil ||
		m.Score != 50 || len(m.Requirements) != 2 || len(m.Requirements[0].EvidenceIDs) != 0 ||
		strings.Join(m.Requirements[1].EvidenceIDs, ",") != f.sql {
		t.Fatalf("retry: %d %s", w.Code, w.Body)
	}
	if w := match(t, e, f.job, e.CookA, nil); w.Code != http.StatusTooManyRequests {
		t.Fatalf("a successful match must consume exactly one action: %d %s", w.Code, w.Body)
	}
}

func TestMatchAuthorizationAndInput(t *testing.T) {
	p := &provider{answer: `{"summary":"","requirements":[]}`}
	e := setup(t, builtin(p.start(t), 5))
	f := seed(t, e)
	if w := match(t, e, f.job, e.CookB, nil); w.Code != 404 {
		t.Fatalf("other owner's job: %d %s", w.Code, w.Body)
	}
	if w := match(t, e, "not-a-uuid", e.CookA, nil); w.Code != 404 {
		t.Fatalf("bad id: %d", w.Code)
	}
	empty := create(t, e, "/api/jobs", map[string]any{"company": "Acme", "title": "No description"}, e.CookA)
	if w := match(t, e, empty, e.CookA, nil); w.Code != 400 {
		t.Fatalf("empty description: %d %s", w.Code, w.Body)
	}
	e2 := setup(t, builtin(p.start(t), 5)) // fresh user without verified evidence
	j2 := create(t, e2, "/api/jobs", map[string]any{"company": "C", "title": "T", "description": "d"}, e2.CookA)
	create(t, e2, "/api/evidence", map[string]any{"kind": "skill", "title": "unverified"}, e2.CookA)
	if w := match(t, e2, j2, e2.CookA, nil); w.Code != 400 || !strings.Contains(w.Body.String(), "verify some evidence") {
		t.Fatalf("no verified evidence: %d %s", w.Code, w.Body)
	}
	for name, hdr := range map[string]map[string]string{
		"unknown provider": {"X-AI-Provider": "gemini"},
		"anthropic no key": {"X-AI-Provider": "anthropic"},
		"openai no key":    {"X-AI-Provider": "openai"},
		"ssrf base url":    {"X-AI-Provider": "openai", "X-AI-Key": "k", "X-AI-Base-URL": "http://169.254.169.254/latest"},
	} {
		if w := match(t, e, f.job, e.CookA, hdr); w.Code != 400 {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}
	if n := p.calls.Load(); n != 0 {
		t.Fatalf("provider called %d times for rejected requests", n)
	}
	if w := apitest.Do(t, e.H, "GET", "/api/ai/status", nil, nil); w.Code != 401 {
		t.Fatalf("status without auth: %d", w.Code)
	}
}

func TestDailyCapCountsBuiltinOnly(t *testing.T) {
	p := &provider{answer: `{"summary":"","requirements":[]}`}
	e := setup(t, builtin(p.start(t), 2))
	f := seed(t, e)
	for i := range 2 {
		if w := match(t, e, f.job, e.CookA, nil); w.Code != 200 {
			t.Fatalf("call %d: %d %s", i, w.Code, w.Body)
		}
	}
	if w := match(t, e, f.job, e.CookA, map[string]string{"X-AI-Provider": "builtin"}); w.Code != 429 || !strings.Contains(w.Body.String(), "Daily free AI limit") {
		t.Fatalf("third call: %d %s", w.Code, w.Body)
	}
	if n := p.calls.Load(); n != 2 {
		t.Fatalf("provider called %d times, want 2 (capped call must not reach it)", n)
	}
	byo := map[string]string{"X-AI-Provider": "anthropic", "X-AI-Key": "sk-ant-x"}
	for range 2 {
		if w := match(t, e, f.job, e.CookA, byo); w.Code != 200 || !strings.Contains(w.Body.String(), `"provider":"anthropic"`) {
			t.Fatalf("BYO call after cap: %d %s", w.Code, w.Body)
		}
	}
	var st ai.Status
	json.Unmarshal(apitest.Do(t, e.H, "GET", "/api/ai/status", nil, e.CookA).Body.Bytes(), &st)
	if !st.BuiltinAvailable || st.UsedToday != 2 || st.DailyLimit != 2 || st.BuiltinModel != ai.DefaultBuiltinModel || st.CustomBaseURLAllowed {
		t.Fatalf("status A: %+v", st)
	}
	json.Unmarshal(apitest.Do(t, e.H, "GET", "/api/ai/status", nil, e.CookB).Body.Bytes(), &st)
	if st.UsedToday != 0 {
		t.Fatalf("B's usage: %+v", st)
	}
	if w := match(t, e, create(t, e, "/api/jobs", map[string]any{"company": "B", "title": "T", "description": "d"}, e.CookB), e.CookB, nil); w.Code == 429 {
		t.Fatalf("A's cap applied to B")
	}
}

func TestBuiltinUnconfigured(t *testing.T) {
	e := setup(t, ai.Config{DailyLimit: 20})
	f := seed(t, e)
	if w := match(t, e, f.job, e.CookA, nil); w.Code != 503 || !strings.Contains(w.Body.String(), "isn't set up") {
		t.Fatalf("unconfigured: %d %s", w.Code, w.Body)
	}
	var st ai.Status
	json.Unmarshal(apitest.Do(t, e.H, "GET", "/api/ai/status", nil, e.CookA).Body.Bytes(), &st)
	if st.BuiltinAvailable || st.UsedToday != 0 {
		t.Fatalf("status: %+v", st)
	}
}

func TestCustomBaseURLAndKeyNotEchoed(t *testing.T) {
	const key = "sk-very-secret-key"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key || r.URL.Path != "/v1/chat/completions" {
			t.Errorf("upstream request: %s %v", r.URL.Path, r.Header)
		}
		w.WriteHeader(400)
		io.WriteString(w, `{"error":{"message":"bad request for key `+key+`"}}`)
	}))
	t.Cleanup(upstream.Close)
	hdr := map[string]string{"X-AI-Provider": "openai", "X-AI-Key": key, "X-AI-Base-URL": upstream.URL + "/v1", "X-AI-Model": "llama3"}

	hosted := setup(t, ai.Config{DailyLimit: 20})
	f := seed(t, hosted)
	if w := match(t, hosted, f.job, hosted.CookA, hdr); w.Code != 400 || strings.Contains(w.Body.String(), key) {
		t.Fatalf("hosted must reject localhost base URL: %d %s", w.Code, w.Body)
	}

	self := setup(t, ai.Config{DailyLimit: 20, AllowCustomBaseURL: true})
	f = seed(t, self)
	w := match(t, self, f.job, self.CookA, hdr)
	if w.Code != 502 || !strings.Contains(w.Body.String(), "AI provider error: 400") || strings.Contains(w.Body.String(), key) {
		t.Fatalf("self-hosted upstream error: %d %s", w.Code, w.Body)
	}
}

// A provider failure (here our free capacity running out at Cloudflare) gives the user's daily use back.
func TestFailedCallIsNotCounted(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		io.WriteString(w, `{"errors":[{"message":"daily free allocation used up"}]}`)
	}))
	defer srv.Close()
	e := setup(t, builtin(srv.URL, 2))
	f := seed(t, e)
	for range 3 {
		if w := match(t, e, f.job, e.CookA, nil); w.Code != 429 || !strings.Contains(w.Body.String(), "out of capacity") {
			t.Fatalf("failed call: %d %s", w.Code, w.Body)
		}
	}
	var st ai.Status
	json.Unmarshal(apitest.Do(t, e.H, "GET", "/api/ai/status", nil, e.CookA).Body.Bytes(), &st)
	if st.UsedToday != 0 {
		t.Fatalf("failed calls must not use the daily allowance: used %d", st.UsedToday)
	}
}

// An answer the server cannot read gives the user's daily use back, like a provider failure does.
func TestUnreadableAnswerIsNotCounted(t *testing.T) {
	p := &provider{answer: `"not the JSON we asked for"`}
	e := setup(t, builtin(p.start(t), 2))
	f := seed(t, e)
	if w := match(t, e, f.job, e.CookA, nil); w.Code != 502 {
		t.Fatalf("unreadable answer: %d %s", w.Code, w.Body)
	}
	var st ai.Status
	json.Unmarshal(apitest.Do(t, e.H, "GET", "/api/ai/status", nil, e.CookA).Body.Bytes(), &st)
	if st.UsedToday != 0 {
		t.Fatalf("an unreadable answer must not use the daily allowance: used %d", st.UsedToday)
	}
}
