// Package aieval scores a built-in AI model on the real product flows (resume extraction, match,
// tailoring, cover letter) through the public API, so a model or prompt change can be judged before
// it ships. It never runs in normal test runs.
//
// Gemini models (name starts with "gemini") always run live and need GEMINI_API_KEY:
//
//	OFFERBASE_EVAL_MODEL=gemini-3.5-flash-lite go test ./internal/aieval -run Eval -v
//
// Live Workers AI (calls Cloudflare, uses free neurons):
//
//	OFFERBASE_EVAL_MODEL=@cf/google/gemma-4-26b-a4b-it OFFERBASE_CF_ACCOUNT_ID=... OFFERBASE_CF_AI_TOKEN=... \
//	  go test ./internal/aieval -run Eval -v
//
// Record/replay (no token needed): set OFFERBASE_EVAL_DIR. Each request is written to
// <dir>/prompts/<step>.json; answers are read from <dir>/<model>/<step>.json (the model's raw JSON
// answer). Steps without an answer fail and are listed, so they can be answered by any means and the
// run repeated. Evidence IDs are replaced by stable aliases in both directions.
package aieval

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/offerbase/offerbase/internal/ai"
	"github.com/offerbase/offerbase/internal/dbtest"
	"github.com/offerbase/offerbase/internal/server"
)

var uuidRE = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

// proxy stands in for Workers AI: it forwards to Cloudflare (live) or replays recorded answers.
type proxy struct {
	mu                    sync.Mutex
	dir, model            string
	account, token        string // live mode when token is set
	step                  string
	n                     int
	real2alias, alias2rel map[string]string
	missing               []string
}

func (p *proxy) at(step string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.step, p.n = step, 0
}

func (p *proxy) alias(s string) string {
	return uuidRE.ReplaceAllStringFunc(s, func(id string) string {
		if a, ok := p.real2alias[id]; ok {
			return a
		}
		a := fmt.Sprintf("00000000-0000-4000-8000-%012d", len(p.real2alias)+1)
		p.real2alias[id], p.alias2rel[a] = a, id
		return a
	})
}

func (p *proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.n++
	key := fmt.Sprintf("%s-%d", p.step, p.n)
	raw, _ := io.ReadAll(r.Body)
	body := p.alias(string(raw))
	var answer []byte
	if p.dir != "" {
		os.MkdirAll(filepath.Join(p.dir, "prompts"), 0o755)
		os.WriteFile(filepath.Join(p.dir, "prompts", key+".json"), []byte(body), 0o644)
	}
	file := filepath.Join(p.dir, strings.NewReplacer("/", "_", "@", "").Replace(p.model), key+".json")
	switch {
	case p.token != "":
		req, _ := http.NewRequestWithContext(r.Context(), "POST", "https://api.cloudflare.com/client/v4/accounts/"+p.account+"/ai/run/"+p.model, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+p.token)
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			http.Error(w, "upstream", http.StatusBadGateway)
			return
		}
		defer res.Body.Close()
		var out struct {
			Result struct {
				Response json.RawMessage `json:"response"`
			} `json:"result"`
		}
		b, _ := io.ReadAll(res.Body)
		if res.StatusCode != 200 || json.Unmarshal(b, &out) != nil {
			http.Error(w, "upstream "+res.Status, http.StatusBadGateway)
			return
		}
		answer = out.Result.Response
		if p.dir != "" {
			os.MkdirAll(filepath.Dir(file), 0o755)
			os.WriteFile(file, answer, 0o644)
		}
	default:
		b, err := os.ReadFile(file)
		if err != nil {
			p.missing = append(p.missing, key)
			http.Error(w, "no recorded answer", http.StatusInternalServerError)
			return
		}
		answer = bytes.TrimSpace(b)
	}
	// Aliases back to this run's real IDs.
	s := uuidRE.ReplaceAllStringFunc(string(answer), func(a string) string {
		if id, ok := p.alias2rel[a]; ok {
			return id
		}
		return a
	})
	if !json.Valid([]byte(s)) { // plain-text answer: Workers AI returns it as a JSON string
		b, _ := json.Marshal(s)
		s = string(b)
	}
	io.WriteString(w, `{"success":true,"result":{"response":`+s+`}}`)
}

type client struct {
	t      *testing.T
	h      http.Handler
	cookie *http.Cookie
}

func (c *client) do(method, path string, body, out any) int {
	c.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	r := httptest.NewRequest(method, path, &buf)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Offerbase-Client", "eval")
	r.Header.Set("X-AI-Provider", "builtin")
	if c.cookie != nil {
		r.AddCookie(c.cookie)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	if out != nil && w.Code < 300 {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			c.t.Fatalf("%s %s: decode: %v", method, path, err)
		}
	}
	if w.Code >= 300 {
		c.t.Logf("%s %s → %d %s", method, path, w.Code, strings.TrimSpace(w.Body.String()))
	}
	return w.Code
}

func (c *client) signup(email string) {
	c.t.Helper()
	in := map[string]string{"email": email, "password": "eval-password-123"}
	if code := c.do("POST", "/api/auth/signup", in, nil); code >= 300 {
		c.t.Fatalf("signup: %d", code)
	}
	r := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(`{"email":"`+email+`","password":"eval-password-123"}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Offerbase-Client", "eval")
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	for _, ck := range w.Result().Cookies() {
		if ck.Name == "ob_session" {
			c.cookie = ck
		}
	}
	if c.cookie == nil {
		c.t.Fatalf("login: %d %s", w.Code, w.Body)
	}
}

func (c *client) create(path string, body any) string {
	c.t.Helper()
	var out struct{ ID string }
	if code := c.do("POST", path, body, &out); code != 201 {
		c.t.Fatalf("POST %s: %d", path, code)
	}
	return out.ID
}

const backendJob = `Senior Backend Engineer, Payments. We are looking for an engineer to build and run our payment platform.
Requirements:
- 5+ years building backend services in Go or a similar modern language
- Experience running services on Kubernetes in production
- Strong PostgreSQL skills, including query tuning
- Experience with event streaming such as Kafka
- Has led or mentored other engineers
Nice to have:
- Terraform and AWS
- Observability with Prometheus and Grafana
We value curiosity and a collaborative mindset.`

const salesJob = `Enterprise Account Executive. We are hiring a sales professional to close new enterprise business.
Requirements:
- 5+ years of quota-carrying B2B SaaS sales experience
- Track record of closing six-figure enterprise deals
- Experience running a full sales cycle with procurement and legal
- Skilled with Salesforce and outbound prospecting
- Experience negotiating multi-year contracts
Nice to have:
- Experience selling to financial services
- Has managed a book of named accounts`

// The verified evidence the match, tailoring and letter steps work from.
var evidence = []map[string]any{
	{"kind": "role", "title": "Senior Software Engineer at Acme Payments", "body": "Jan 2021 – Present, London. Backend engineering for card payments."},
	{"kind": "achievement", "title": "Rebuilt the card authorisation service", "body": "Led a team of 6 engineers that rebuilt the card authorisation service in Go on Kubernetes, serving 40 million requests per day."},
	{"kind": "achievement", "title": "Reduced checkout latency", "body": "Reduced p99 checkout latency by 35% by adding Redis caching and tuning PostgreSQL indexes and queries."},
	{"kind": "achievement", "title": "Moved batch jobs to Kafka", "body": "Migrated 3 batch jobs to event pipelines on Kafka, cutting settlement delays from 24 hours to 15 minutes."},
	{"kind": "achievement", "title": "Mentoring", "body": "Mentored 5 engineers through promotion and ran 2 system design workshops each quarter."},
	{"kind": "role", "title": "Software Engineer at Brightside Analytics", "body": "03/2017 – 12/2020, Manchester. Data platform services."},
	{"kind": "achievement", "title": "Job scheduler in Go", "body": "Developed a concurrency-safe job scheduler in Go that ran 10,000 jobs per hour with high availability."},
	{"kind": "skill", "title": "Go"},
	{"kind": "skill", "title": "PostgreSQL"},
	{"kind": "education", "title": "BSc Computer Science, University of Leeds", "body": "2012 – 2015"},
}

type report struct {
	Model         string   `json:"model"`
	ExtractKept   int      `json:"extract_kept"`
	ExtractSkip   int      `json:"extract_skipped"`
	ExtractFacts  int      `json:"extract_key_facts_found"` // of 4
	StrongScore   int      `json:"match_backend_score"`
	StrongReqs    int      `json:"match_backend_requirements"`
	WeakScore     int      `json:"match_sales_score"`
	TailorBullets int      `json:"tailor_bullets"`
	TailorDropped int      `json:"tailor_dropped"`
	LetterParas   int      `json:"letter_paragraphs"`
	LetterDropped int      `json:"letter_dropped"`
	Failures      []string `json:"failures"`
}

func TestEval(t *testing.T) {
	model, dir := os.Getenv("OFFERBASE_EVAL_MODEL"), os.Getenv("OFFERBASE_EVAL_DIR")
	token := os.Getenv("OFFERBASE_CF_AI_TOKEN")
	gemini := strings.HasPrefix(model, "gemini")
	if model == "" || (dir == "" && token == "" && !gemini) {
		t.Skip("set OFFERBASE_EVAL_MODEL and either OFFERBASE_EVAL_DIR (record/replay) or the Cloudflare env vars (live)")
	}
	p := &proxy{dir: dir, model: model, account: os.Getenv("OFFERBASE_CF_ACCOUNT_ID"), token: token,
		real2alias: map[string]string{}, alias2rel: map[string]string{}}
	srv := httptest.NewServer(p)
	defer srv.Close()
	cfg := ai.Config{CFAccountID: "acct", CFToken: "eval", BuiltinModel: model, DailyLimit: 100, CFBaseURL: srv.URL}
	if gemini { // always live, straight to Google
		cfg = ai.Config{GeminiKey: os.Getenv("GEMINI_API_KEY"), GeminiModel: model, DailyLimit: 100}
	}
	h, _, err := server.New(server.Config{Pool: dbtest.New(t), AllowSignup: true, AI: cfg})
	if err != nil {
		t.Fatal(err)
	}
	rep := report{Model: model}
	fail := func(format string, a ...any) { rep.Failures = append(rep.Failures, fmt.Sprintf(format, a...)) }

	// 1. Resume → evidence (own user, so it doesn't change the prompts below).
	resume, err := os.ReadFile("../review/testdata/strong.txt")
	if err != nil {
		t.Fatal(err)
	}
	u1 := &client{t: t, h: h}
	u1.signup("eval-extract@example.com")
	rid := u1.create("/api/resumes", map[string]string{"name": "resume", "text": string(resume)})
	var ex struct {
		Created []struct{ Title, Body string }
		Skipped int
	}
	p.at("extract")
	if code := u1.do("POST", "/api/resumes/"+rid+"/extract", nil, &ex); code != 200 {
		fail("extract: HTTP %d", code)
	}
	rep.ExtractKept, rep.ExtractSkip = len(ex.Created), ex.Skipped
	all := fmt.Sprint(ex.Created)
	for _, fact := range []string{"40 million", "35%", "Kafka", "University of Leeds"} {
		if strings.Contains(all, fact) {
			rep.ExtractFacts++
		}
	}
	if rep.ExtractKept < 12 {
		fail("extract: kept %d items, want at least 12 from a 20-bullet resume", rep.ExtractKept)
	}
	if rep.ExtractFacts < 4 {
		fail("extract: only %d of 4 key facts survived", rep.ExtractFacts)
	}

	// 2–4. Match, tailor and letter from a fixed set of verified evidence.
	u2 := &client{t: t, h: h}
	u2.signup("eval-match@example.com")
	u2.do("PUT", "/api/profile", map[string]any{"full_name": "Ada Example", "headline": "Senior Backend Engineer", "location": "London"}, nil)
	for _, e := range evidence {
		e["verified"] = true
		u2.create("/api/evidence", e)
	}
	backend := u2.create("/api/jobs", map[string]any{"company": "Globex", "title": "Senior Backend Engineer, Payments", "description": backendJob})
	sales := u2.create("/api/jobs", map[string]any{"company": "Initech", "title": "Enterprise Account Executive", "description": salesJob})

	var m ai.Match
	p.at("match-backend")
	if code := u2.do("POST", "/api/jobs/"+backend+"/match", nil, &m); code != 200 {
		fail("match backend: HTTP %d", code)
	}
	rep.StrongScore, rep.StrongReqs = m.Score, len(m.Requirements)
	if m.Score < 60 {
		fail("match backend: score %d, want at least 60 for a strong fit", m.Score)
	}
	if n := len(m.Requirements); n < 3 || n > 12 {
		fail("match backend: %d requirements, want 3 to 12", n)
	}
	m = ai.Match{}
	p.at("match-sales")
	if code := u2.do("POST", "/api/jobs/"+sales+"/match", nil, &m); code != 200 {
		fail("match sales: HTTP %d", code)
		rep.WeakScore = -1
	} else if rep.WeakScore = m.Score; m.Score > 30 {
		fail("match sales: score %d, want at most 30 for an unrelated job", m.Score)
	}

	var tl struct {
		Content struct {
			Experience []struct{ Bullets []struct{ Text string } }
		}
		Dropped int
	}
	p.at("tailor")
	if code := u2.do("POST", "/api/jobs/"+backend+"/tailor", nil, &tl); code >= 300 {
		fail("tailor: HTTP %d", code)
	}
	for _, g := range tl.Content.Experience {
		rep.TailorBullets += len(g.Bullets)
	}
	rep.TailorDropped = tl.Dropped
	if rep.TailorBullets < 4 {
		fail("tailor: %d grounded bullets, want at least 4", rep.TailorBullets)
	}
	if tl.Dropped > rep.TailorBullets {
		fail("tailor: grounding dropped %d items, more than the %d kept", tl.Dropped, rep.TailorBullets)
	}

	var lt struct {
		Paragraphs []struct{ Text string }
		Dropped    int
	}
	p.at("letter")
	if code := u2.do("POST", "/api/jobs/"+backend+"/cover-letter", nil, &lt); code != 200 {
		fail("letter: HTTP %d", code)
	}
	rep.LetterParas, rep.LetterDropped = len(lt.Paragraphs), lt.Dropped
	if rep.LetterParas < 2 {
		fail("letter: %d grounded paragraphs, want at least 2", rep.LetterParas)
	}

	b, _ := json.MarshalIndent(rep, "", "  ")
	t.Logf("\n%s", b)
	if len(p.missing) > 0 {
		t.Fatalf("no recorded answers for %v: answer the prompts in %s/prompts and re-run", p.missing, dir)
	}
	if len(rep.Failures) > 0 {
		t.Fatalf("%s does not meet the bar:\n- %s", model, strings.Join(rep.Failures, "\n- "))
	}
}
