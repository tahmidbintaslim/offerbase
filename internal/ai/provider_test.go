package ai

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/offerbase/offerbase/internal/apperr"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/offerbase/offerbase/internal/jobs"
)

// fake records the last request and answers with status/body.
type fake struct {
	status int
	body   string
	path   string
	hdr    http.Header
	req    map[string]any
}

func (f *fake) server(t *testing.T) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.path, f.hdr = r.URL.Path, r.Header.Clone()
		b, _ := io.ReadAll(r.Body)
		f.req = nil
		json.Unmarshal(b, &f.req)
		w.WriteHeader(f.status)
		io.WriteString(w, f.body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

const answer = `{"summary":"ok","requirements":[]}`

func TestWorkersAIRequestAndBothResponseShapes(t *testing.T) {
	for name, resp := range map[string]string{
		"object": `{"success":true,"result":{"response":` + answer + `}}`,
		"string": `{"success":true,"result":{"response":` + mustJSON(answer) + `}}`,
	} {
		t.Run(name, func(t *testing.T) {
			f := &fake{status: 200, body: resp}
			c := &WorkersAI{BaseURL: f.server(t), Account: "acct", Token: "cf-token", Model: DefaultBuiltinModel}
			got, err := c.Complete(context.Background(), "sys", "usr", matchSchema)
			if err != nil {
				t.Fatal(err)
			}
			var v map[string]any
			if json.Unmarshal([]byte(got), &v) != nil || v["summary"] != "ok" {
				t.Fatalf("answer %q", got)
			}
			if f.path != "/accounts/acct/ai/run/@cf/meta/llama-3.3-70b-instruct-fp8-fast" || f.hdr.Get("Authorization") != "Bearer cf-token" {
				t.Fatalf("request: %s %v", f.path, f.hdr)
			}
			rf, _ := f.req["response_format"].(map[string]any)
			msgs, _ := f.req["messages"].([]any)
			if rf["type"] != "json_schema" || rf["json_schema"] == nil || len(msgs) != 2 || f.req["max_tokens"] == nil {
				t.Fatalf("body: %v", f.req)
			}
		})
	}
}

func mustJSON(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func TestWorkersAINotSuccess(t *testing.T) {
	f := &fake{status: 200, body: `{"success":false,"result":null}`}
	c := &WorkersAI{BaseURL: f.server(t), Account: "a", Token: "t", Model: "m"}
	if _, err := c.Complete(context.Background(), "s", "u", matchSchema); err == nil || !strings.Contains(err.Error(), "AI provider error") {
		t.Fatalf("err = %v", err)
	}
}

func TestWorkersAIRejectsEmptyAnswers(t *testing.T) {
	for _, tt := range []struct {
		name string
		body string
	}{
		{"missing", `{"success":true,"result":{}}`},
		{"null result", `{"success":true,"result":null}`},
		{"null response", `{"success":true,"result":{"response":null}}`},
		{"empty string", `{"success":true,"result":{"response":""}}`},
		{"blank string", `{"success":true,"result":{"response":" \t"}}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := &fake{status: 200, body: tt.body}
			p := &WorkersAI{BaseURL: f.server(t), Account: "acct", Token: "test", Model: DefaultBuiltinModel}
			got, err := p.Complete(t.Context(), "system", "synthetic user", json.RawMessage(`{"type":"object"}`))
			if got != "" || err == nil || !strings.Contains(err.Error(), "empty answer") {
				t.Fatalf("got (%q, %v), want empty answer error", got, err)
			}
		})
	}
}

func TestAnthropicRequestAndFencedAnswer(t *testing.T) {
	f := &fake{status: 200, body: `{"content":[{"type":"text","text":"` + "```json\\n" + `{\"requirements\":[{\"text\":\"Go\",\"evidence_ids\":[]}]}` + "\\n```" + `"}]}`}
	c := &Anthropic{BaseURL: f.server(t), Key: "sk-ant-secret", Model: "claude-haiku-4-5"}
	got, err := c.Complete(context.Background(), "sys", "usr", matchSchema)
	if err != nil {
		t.Fatal(err)
	}
	if f.path != "/v1/messages" || f.hdr.Get("x-api-key") != "sk-ant-secret" || f.hdr.Get("anthropic-version") != "2023-06-01" {
		t.Fatalf("request: %s %v", f.path, f.hdr)
	}
	if f.req["model"] != "claude-haiku-4-5" || f.req["system"] != "sys" || f.req["max_tokens"] == nil {
		t.Fatalf("body: %v", f.req)
	}
	m, err := ground(got, nil)
	if err != nil || len(m.Requirements) != 1 || m.Requirements[0].Text != "Go" {
		t.Fatalf("fenced answer: %q %v %+v", got, err, m)
	}
}

func TestOpenAIRequest(t *testing.T) {
	f := &fake{status: 200, body: `{"choices":[{"message":{"content":` + mustJSON(answer) + `}}]}`}
	c := &OpenAI{BaseURL: f.server(t) + "/v1/", Key: "sk-secret", Model: "gpt-4o-mini"}
	got, err := c.Complete(context.Background(), "sys", "usr", matchSchema)
	if err != nil || got != answer {
		t.Fatalf("answer %q %v", got, err)
	}
	rf, _ := f.req["response_format"].(map[string]any)
	if f.path != "/v1/chat/completions" || f.hdr.Get("Authorization") != "Bearer sk-secret" || f.req["model"] != "gpt-4o-mini" || rf["type"] != "json_object" {
		t.Fatalf("request: %s %v %v", f.path, f.hdr, f.req)
	}
}

func TestProviderErrorsDoNotLeakKey(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
		want   string
	}{
		{401, `{"error":{"message":"Incorrect API key provided: sk-secret"}}`, "401 Unauthorized (check your key)"},
		{400, `{"error":{"message":"bad request for sk-secret"}}`, "400 Bad Request: bad request for [redacted]"},
		{500, `{"errors":[{"message":"JSON Mode couldn't be met"}]}`, "500 Internal Server Error: JSON Mode couldn't be met"},
		{200, `not json`, "unexpected response format"},
	} {
		f := &fake{status: tc.status, body: tc.body}
		c := &OpenAI{BaseURL: f.server(t), Key: "sk-secret", Model: "m"}
		_, err := c.Complete(context.Background(), "s", "u", nil)
		if err == nil || err.Error() != "AI provider error: "+tc.want || strings.Contains(err.Error(), "sk-secret") {
			t.Errorf("%d: err = %v", tc.status, err)
		}
	}
}

func TestBaseURLGuard(t *testing.T) {
	hosted, self := Config{}, Config{AllowCustomBaseURL: true}
	for _, tc := range []struct {
		cfg  Config
		in   string
		want string // "" = rejected
	}{
		{hosted, "", DefaultOpenAIBase},
		{hosted, "https://openrouter.ai/api/v1/", "https://openrouter.ai/api/v1"},
		{hosted, "https://api.groq.com/openai/v1", "https://api.groq.com/openai/v1"},
		{hosted, "http://169.254.169.254", ""},
		{hosted, "http://localhost:11434/v1", ""},
		{hosted, "https://api.openai.com.evil.example/v1", ""},
		{hosted, "https://openrouter.ai/api/v1/../../x", ""},
		{self, "http://localhost:11434/v1", "http://localhost:11434/v1"},
		{self, "file:///etc/passwd", ""},
		{self, "https://user:pw@example.com/v1", ""},
	} {
		got, err := tc.cfg.BaseURL(tc.in)
		if got != tc.want || (tc.want == "") != (err != nil) {
			t.Errorf("BaseURL(%q, custom=%v) = %q, %v; want %q", tc.in, tc.cfg.AllowCustomBaseURL, got, err, tc.want)
		}
	}
}

func TestGround(t *testing.T) {
	const a, b = "11111111-1111-1111-1111-111111111111", "22222222-2222-2222-2222-222222222222"
	const other = "33333333-3333-3333-3333-333333333333" // another user's or unverified evidence
	allowed := map[string]string{a: "Led the Go migration of 12 services", b: "Tuned SQL queries on PostgreSQL"}
	reqs := func(rs ...string) string { return `{"summary":" s ","requirements":[` + strings.Join(rs, ",") + `]}` }
	for _, tc := range []struct {
		name  string
		in    string
		score int
		n     int
		ids   [][]string
	}{
		{"all matched", reqs(`{"text":"Go","must_have":true,"evidence_ids":["` + a + `"]}`), 100, 1, [][]string{{a}}},
		{"drops foreign, invented and duplicate ids", reqs(
			`{"text":"Go","must_have":true,"evidence_ids":["`+a+`","`+strings.ToUpper(a)+`","`+other+`","made-up"]}`,
			`{"text":"K8s","must_have":false,"evidence_ids":["`+other+`"]}`,
			`{"text":"SQL","must_have":false,"evidence_ids":["`+b+`"]}`), 75, 3, [][]string{{a}, {}, {b}}},
		{"drops empty and oversized texts", reqs(
			`{"text":"  ","must_have":true,"evidence_ids":["`+a+`"]}`,
			`{"text":"`+strings.Repeat("x", 501)+`","must_have":true,"evidence_ids":["`+a+`"]}`,
			`{"text":"Go","must_have":true,"evidence_ids":[]}`), 0, 1, [][]string{{}}},
		{"no requirements", reqs(), 0, 0, nil},
		{"caps at 15", reqs(strings.Repeat(`{"text":"Go","must_have":true,"evidence_ids":["`+a+`"]},`, 19) +
			`{"text":"Go","must_have":true,"evidence_ids":["` + a + `"]}`), 100, 15, nil},
		{"soft traits are listed but never scored or backed; must-haves weigh double", reqs(
			`{"text":"Innovative mindset","must_have":true,"soft":true,"evidence_ids":["`+a+`"]}`,
			`{"text":"Production Go","must_have":true,"evidence_ids":["`+a+`"]}`,
			`{"text":"Rust","must_have":true,"evidence_ids":[]}`,
			`{"text":"PostgreSQL","must_have":false,"evidence_ids":["`+b+`"]}`), 60, 4, [][]string{{}, {a}, {}, {b}}},
		{"only soft traits: no score", reqs(`{"text":"Self-starter","must_have":true,"soft":true,"evidence_ids":[]}`), 0, 1, [][]string{{}}},
		{"null ids", reqs(`{"text":"Go","must_have":true,"evidence_ids":null}`), 0, 1, [][]string{{}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := ground(tc.in, allowed)
			if err != nil || m.Score != tc.score || len(m.Requirements) != tc.n || m.Summary != "" {
				t.Fatalf("ground = %+v, %v", m, err)
			}
			for i, want := range tc.ids {
				got := m.Requirements[i].EvidenceIDs
				if got == nil || strings.Join(got, ",") != strings.Join(want, ",") {
					t.Errorf("req %d ids = %v, want %v", i, got, want)
				}
			}
		})
	}
	if _, err := ground("Sure! Here is the JSON:", allowed); err == nil || err.Error() != "AI returned an unreadable answer" {
		t.Fatalf("malformed: %v", err)
	}
}

func TestUserPromptTruncates(t *testing.T) {
	// guards the prompt size so a pasted 100k description doesn't blow the model context
	p := userPrompt(jobs.Job{Title: "T", Description: strings.Repeat("d", 50000)}, nil)
	if len(p) > maxDescription+500 {
		t.Fatalf("prompt length %d", len(p))
	}
}

func TestProviderQuotaIsAPlainMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(429)
		io.WriteString(w, `{"errors":[{"message":"AiError: you have used up your daily free allocation, please upgrade"}]}`)
	}))
	defer srv.Close()
	c := &WorkersAI{BaseURL: srv.URL, Account: "a", Token: "t", Model: "m"}
	_, err := c.Complete(context.Background(), "s", "u", nil)
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindRateLimited || strings.Contains(ae.Msg, "upgrade") {
		t.Fatalf("429 must become a plain rate-limit message: %v", err)
	}
}

func TestOverloadedProviderIsRetriedOnce(t *testing.T) {
	retryDelay = time.Millisecond
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		io.WriteString(w, `{"choices":[{"message":{"content":"{}"}}]}`)
	}))
	defer srv.Close()
	got, err := (&OpenAI{BaseURL: srv.URL, Key: "k", Model: "m"}).Complete(context.Background(), "s", "u", nil)
	if err != nil || got != "{}" || calls.Load() != 2 {
		t.Fatalf("retry: %q %v calls=%d", got, err, calls.Load())
	}
}
