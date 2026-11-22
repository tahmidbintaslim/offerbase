package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/apperr"
	"github.com/offerbase/offerbase/internal/evidence"
	"github.com/offerbase/offerbase/internal/jobs"
)

// Config is validated at startup. The *BaseURL fields are for tests; empty means the real endpoints.
// The built-in AI is Workers AI, then Gemini when Workers AI fails (or Gemini alone if only its key is set).
type Config struct {
	CFAccountID        string
	CFToken            string
	BuiltinModel       string
	GeminiKey          string
	GeminiModel        string
	GeminiBaseURL      string
	DailyLimit         int
	AllowCustomBaseURL bool
	CFBaseURL          string
	AnthropicBaseURL   string
}

func (c Config) workersAI() bool        { return c.CFAccountID != "" && c.CFToken != "" }
func (c Config) builtinAvailable() bool { return c.workersAI() || c.GeminiKey != "" }

// builtinModel names what may answer a built-in call, for display and for the stored record.
func (c Config) builtinModel() string {
	gemini := or(c.GeminiModel, DefaultGeminiModel)
	switch cf := or(c.BuiltinModel, DefaultBuiltinModel); {
	case !c.workersAI() && c.GeminiKey != "":
		return gemini
	case c.GeminiKey != "":
		// shortcut: the label names both rather than which one answered; return the answering model from Complete if that matters.
		return cf + " (or " + gemini + " when at capacity)"
	default:
		return cf
	}
}

// hostedBaseURLs are the OpenAI-compatible APIs a hosted server may call (SSRF guard).
var hostedBaseURLs = []string{
	"https://api.openai.com/v1",
	"https://openrouter.ai/api/v1",
	"https://api.groq.com/openai/v1",
	"https://api.together.xyz/v1",
	"https://api.mistral.ai/v1",
}

// BaseURL returns the OpenAI-compatible base URL to call for the user-supplied value v.
func (c Config) BaseURL(v string) (string, error) {
	v = strings.TrimRight(strings.TrimSpace(v), "/")
	if v == "" {
		return DefaultOpenAIBase, nil
	}
	for _, ok := range hostedBaseURLs {
		if v == ok {
			return v, nil
		}
	}
	if c.AllowCustomBaseURL {
		if u, err := url.Parse(v); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && u.User == nil {
			return v, nil
		}
		return "", apperr.Invalid("X-AI-Base-URL must be an http(s) URL")
	}
	return "", apperr.Invalid("X-AI-Base-URL is not an allowed provider on this server")
}

// Choice is the caller's provider selection, from the X-AI-* headers.
type Choice struct{ Provider, Key, BaseURL, Model string }

type Requirement struct {
	Text        string   `json:"text"`
	MustHave    bool     `json:"must_have"`
	Soft        bool     `json:"soft"` // a trait (e.g. "self-starter") a resume can't prove; shown, never scored
	EvidenceIDs []string `json:"evidence_ids"`
}

type Match struct {
	Score        int           `json:"score"`
	Summary      string        `json:"summary"`
	Provider     string        `json:"provider"`
	Model        string        `json:"model"`
	Requirements []Requirement `json:"requirements"`
}

type Status struct {
	BuiltinAvailable     bool   `json:"builtin_available"`
	BuiltinModel         string `json:"builtin_model"`
	BuiltinGemini        bool   `json:"builtin_gemini"` // Google Gemini may answer built-in calls
	DailyLimit           int    `json:"daily_limit"`
	UsedToday            int    `json:"used_today"`
	CustomBaseURLAllowed bool   `json:"custom_base_url_allowed"`
}

type Service struct {
	Pool     *pgxpool.Pool
	Jobs     *jobs.Service
	Evidence *evidence.Service
	Cfg      Config
}

const (
	maxDescription   = 12000
	maxEvidenceBody  = 300
	maxEvidenceItems = 80 // shortcut: newest 80 verified items fit the free model's context; rank by relevance if users have more
	maxRequirements  = 15
	maxReqText       = 500
	maxSummary       = 2000
)

var matchSchema = json.RawMessage(`{"type":"object","properties":{"summary":{"type":"string"},` +
	`"requirements":{"type":"array","items":{"type":"object","properties":{"text":{"type":"string"},` +
	`"must_have":{"type":"boolean"},"soft":{"type":"boolean"},"evidence_ids":{"type":"array","items":{"type":"string"}}},` +
	`"required":["text","must_have","soft","evidence_ids"]}}},"required":["summary","requirements"]}`)

var systemPrompt = `You compare a job description with a candidate's verified evidence.
1. Extract 3 to 12 requirements from the job description. Set must_have to true for hard requirements and false for nice-to-haves. Set soft to true for personality traits, attitudes and values (e.g. "self-starter", "innovative mindset", "values alignment", "comfortable with ambiguity") that a resume cannot prove; soft requirements get an empty evidence list.
2. For each requirement, list the IDs of evidence items that directly demonstrate it. Use only IDs from the provided evidence list. Be strict: an item counts only if its own words show the requirement (a backend project does not show sales experience; nothing shows a "mindset" or company values unless it says so). If nothing directly supports a requirement, return an empty list; gaps are useful to the candidate. Never invent facts, skills or IDs.
3. Write a one or two sentence summary of the fit, based only on the evidence.
Respond with JSON only, no prose and no code fences, matching this JSON schema:
` + string(matchSchema)

// Provider returns the provider and model for the caller's choice. Callers using "builtin" must also call Count.
func (s *Service) Provider(c Choice) (Provider, string, error) {
	switch c.Provider {
	case "builtin":
		if !s.Cfg.builtinAvailable() {
			return nil, "", apperr.New(apperr.KindUnavailable, "Offerbase free AI isn't set up on this server; add your own key in Settings")
		}
		var chain fallback
		if s.Cfg.workersAI() {
			chain = append(chain, &WorkersAI{BaseURL: s.Cfg.CFBaseURL, Account: s.Cfg.CFAccountID, Token: s.Cfg.CFToken, Model: or(s.Cfg.BuiltinModel, DefaultBuiltinModel)})
		}
		if s.Cfg.GeminiKey != "" {
			chain = append(chain, &OpenAI{BaseURL: or(s.Cfg.GeminiBaseURL, geminiBase), Key: s.Cfg.GeminiKey, Model: or(s.Cfg.GeminiModel, DefaultGeminiModel)})
		}
		return chain, s.Cfg.builtinModel(), nil
	case "anthropic", "openai":
		if c.Key == "" {
			return nil, "", apperr.Invalid("X-AI-Key is required for your own " + c.Provider + " key")
		}
		if c.Provider == "anthropic" {
			m := or(c.Model, DefaultAnthropicModel)
			return &Anthropic{BaseURL: s.Cfg.AnthropicBaseURL, Key: c.Key, Model: m}, m, nil
		}
		base, err := s.Cfg.BaseURL(c.BaseURL)
		if err != nil {
			return nil, "", err
		}
		m := or(c.Model, DefaultOpenAIModel)
		return &OpenAI{BaseURL: base, Key: c.Key, Model: m}, m, nil
	}
	return nil, "", apperr.Invalid("X-AI-Provider must be builtin, anthropic or openai")
}

func or(v, def string) string {
	if v = strings.TrimSpace(v); v != "" {
		return v
	}
	return def
}

// Match sends the owner's job and verified evidence to the chosen provider and grounds the answer.
func (s *Service) Match(ctx context.Context, ownerID, jobID string, c Choice) (Match, error) {
	p, model, err := s.Provider(c)
	if err != nil {
		return Match{}, err
	}
	j, err := s.Jobs.Get(ctx, ownerID, jobID)
	if err != nil {
		return Match{}, err
	}
	if strings.TrimSpace(j.Description) == "" {
		return Match{}, apperr.Invalid("Add a job description first")
	}
	ev, err := s.Evidence.List(ctx, ownerID, evidence.Filter{VerifiedOnly: true})
	if err != nil {
		return Match{}, fmt.Errorf("load evidence: %w", err)
	}
	if len(ev) == 0 {
		return Match{}, apperr.Invalid("Add and verify some evidence first")
	}
	ev = ev[:min(len(ev), maxEvidenceItems)]
	metered, err := s.Metered(ctx, ownerID, c, p)
	if err != nil {
		return Match{}, err
	}
	text, err := metered.Complete(ctx, systemPrompt, userPrompt(j, ev), matchSchema)
	if err != nil {
		return Match{}, err
	}
	allowed := make(map[string]string, len(ev))
	for _, it := range ev {
		allowed[it.ID] = strings.TrimSpace(it.Title + ". " + truncate(it.Body, 300))
	}
	m, err := ground(text, allowed)
	if err != nil {
		return Match{}, err
	}
	// shortcut: the verify call isn't counted against the daily cap (one user action = one use); count it if free capacity gets tight.
	verify(ctx, p, &m, allowed)
	m.Provider, m.Model = c.Provider, model
	return m, nil
}

var verifySchema = json.RawMessage(`{"type":"object","properties":{"verdicts":{"type":"array","items":{"type":"object",` +
	`"properties":{"pair":{"type":"integer"},"supported":{"type":"boolean"}},"required":["pair","supported"]}}},"required":["verdicts"]}`)

var verifyPrompt = `You check claimed links between job requirements and a candidate's evidence.
For each numbered pair, set supported=false when the evidence is about a different skill, domain or kind of work than the requirement: for example software engineering work offered for a sales, marketing, enablement, finance or people-management requirement, or a general achievement offered for a specific tool or language it never mentions.
Otherwise set supported=true. Related work counts: production backend services count for backend experience, a Go project counts for "a modern backend language". Judge the evidence text only.
Respond with JSON only, no prose and no code fences, matching this JSON schema:
` + string(verifySchema)

// verify asks the model a focused yes/no question for every requirement–evidence link and removes the ones
// it rejects, then recomputes the score. One bulk mapping over-credits on smaller models; this second look
// is cheap and much stricter. If the check itself fails, the first answer stands.
func verify(ctx context.Context, p Provider, m *Match, titles map[string]string) {
	type pair struct{ req, id int }
	var pairs []pair
	var b strings.Builder
	for ri, r := range m.Requirements {
		for ei, id := range r.EvidenceIDs {
			pairs = append(pairs, pair{ri, ei})
			fmt.Fprintf(&b, "%d. Requirement: %s\n   Evidence: %s\n", len(pairs), r.Text, titles[id])
		}
	}
	if len(pairs) == 0 {
		return
	}
	text, err := p.Complete(ctx, verifyPrompt, b.String(), verifySchema)
	if err != nil {
		return
	}
	var out struct {
		Verdicts []struct {
			Pair      int  `json:"pair"`
			Supported bool `json:"supported"`
		} `json:"verdicts"`
	}
	if json.Unmarshal([]byte(Unfence(text)), &out) != nil {
		return
	}
	drop := map[pair]bool{}
	for _, v := range out.Verdicts {
		if v.Pair >= 1 && v.Pair <= len(pairs) && !v.Supported {
			drop[pairs[v.Pair-1]] = true
		}
	}
	for ri := range m.Requirements {
		kept := []string{}
		for ei, id := range m.Requirements[ri].EvidenceIDs {
			if !drop[pair{ri, ei}] {
				kept = append(kept, id)
			}
		}
		m.Requirements[ri].EvidenceIDs = kept
	}
	m.Score = score(m.Requirements)
}

// score is the weighted share of non-soft requirements with evidence; must-haves count double.
func score(reqs []Requirement) int {
	var got, total float64
	for _, r := range reqs {
		if r.Soft {
			continue
		}
		w := 1.0
		if r.MustHave {
			w = 2
		}
		total += w
		if len(r.EvidenceIDs) > 0 {
			got += w
		}
	}
	if total == 0 {
		return 0
	}
	return int(math.Round(100 * got / total))
}

const today = "(now() at time zone 'utc')::date"

// Count records one built-in call for today, or fails when the daily limit is reached.
// Metered counts one builtin use against the owner's daily cap and returns a provider that gives the use back
// if its call fails, so provider errors (e.g. our free capacity running out) don't burn the user's allowance.
// Bring-your-own-key choices are not counted.
func (s *Service) Metered(ctx context.Context, ownerID string, c Choice, p Provider) (Provider, error) {
	if c.Provider != "builtin" {
		return p, nil
	}
	if err := s.Count(ctx, ownerID); err != nil {
		return nil, err
	}
	return refunding{p, s, ownerID}, nil
}

type refunding struct {
	Provider
	s     *Service
	owner string
}

func (r refunding) Complete(ctx context.Context, system, user string, schema json.RawMessage) (string, error) {
	out, err := r.Provider.Complete(ctx, system, user, schema)
	if err != nil {
		r.s.refund(r.owner)
	}
	return out, err
}

// refund gives back one counted use; it runs even if the request was cancelled.
func (s *Service) refund(ownerID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := s.Pool.Exec(ctx, `update ai_usage set calls = calls - 1 where owner_id=$1 and day=`+today+` and calls > 0`, ownerID); err != nil {
		slog.Warn("refund AI usage", "err", err)
	}
}

func (s *Service) Count(ctx context.Context, ownerID string) error {
	limited := apperr.New(apperr.KindRateLimited, "Daily free AI limit reached; try tomorrow or use your own key")
	if s.Cfg.DailyLimit < 1 {
		return limited
	}
	var calls int
	err := s.Pool.QueryRow(ctx, `insert into ai_usage(owner_id, day, calls) values($1, `+today+`, 1)
		on conflict (owner_id, day) do update set calls = ai_usage.calls + 1 where ai_usage.calls < $2
		returning calls`, ownerID, s.Cfg.DailyLimit).Scan(&calls)
	if errors.Is(err, pgx.ErrNoRows) {
		return limited
	}
	if err != nil {
		return fmt.Errorf("count AI usage: %w", err)
	}
	return nil
}

func (s *Service) Status(ctx context.Context, ownerID string) (Status, error) {
	st := Status{BuiltinAvailable: s.Cfg.builtinAvailable(), BuiltinModel: s.Cfg.builtinModel(), BuiltinGemini: s.Cfg.GeminiKey != "",
		DailyLimit: s.Cfg.DailyLimit, CustomBaseURLAllowed: s.Cfg.AllowCustomBaseURL}
	err := s.Pool.QueryRow(ctx, "select calls from ai_usage where owner_id=$1 and day="+today, ownerID).Scan(&st.UsedToday)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Status{}, fmt.Errorf("load AI usage: %w", err)
	}
	return st, nil
}

func truncate(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

func userPrompt(j jobs.Job, ev []evidence.Item) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Job title: %s\nCompany: %s\n\nJob description:\n%s\n\nVerified evidence (id | kind | title | body):\n",
		j.Title, j.Company, truncate(j.Description, maxDescription))
	for _, it := range ev {
		body := strings.Join(strings.Fields(truncate(it.Body, maxEvidenceBody)), " ")
		fmt.Fprintf(&b, "%s | %s | %s | %s\n", it.ID, it.Kind, it.Title, body)
	}
	return b.String()
}

// ground parses the model answer and keeps only what the server can vouch for: evidence IDs from
// allowed (the owner's verified items that were sent), sane requirement texts, and a server-side score.
// ground keeps evidence IDs that are the owner's verified items and computes the score on the server:
// soft traits are listed but not scored, must-haves weigh double.
func ground(text string, allowed map[string]string) (Match, error) {
	text = Unfence(text)
	var raw struct {
		Summary      string `json:"summary"`
		Requirements []struct {
			Text        string   `json:"text"`
			MustHave    bool     `json:"must_have"`
			Soft        bool     `json:"soft"`
			EvidenceIDs []string `json:"evidence_ids"`
		} `json:"requirements"`
	}
	if err := json.Unmarshal([]byte(text), &raw); err != nil {
		return Match{}, apperr.New(apperr.KindUpstream, "AI returned an unreadable answer")
	}
	m := Match{Summary: truncate(strings.TrimSpace(raw.Summary), maxSummary), Requirements: []Requirement{}}
	for _, r := range raw.Requirements {
		t := strings.TrimSpace(r.Text)
		if t == "" || len([]rune(t)) > maxReqText {
			continue
		}
		if len(m.Requirements) == maxRequirements {
			break
		}
		ids, seen := []string{}, map[string]bool{}
		for _, id := range r.EvidenceIDs {
			id = strings.ToLower(strings.TrimSpace(id))
			if _, ok := allowed[id]; ok && !seen[id] && !r.Soft {
				seen[id] = true
				ids = append(ids, id)
			}
		}
		m.Requirements = append(m.Requirements, Requirement{Text: t, MustHave: r.MustHave, Soft: r.Soft, EvidenceIDs: ids})
	}
	m.Score = score(m.Requirements)
	return m, nil
}

// Unfence trims a model answer and strips a surrounding ``` code fence, which some models add despite the prompt.
func Unfence(text string) string {
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "```") {
		if i := strings.IndexByte(text, '\n'); i >= 0 {
			text = text[i+1:]
		}
		text = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(text), "```"))
	}
	return text
}
