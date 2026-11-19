package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/apperr"
	"github.com/offerbase/offerbase/internal/evidence"
	"github.com/offerbase/offerbase/internal/jobs"
)

// Config is validated at startup. CFBaseURL and AnthropicBaseURL are for tests; empty means the real endpoints.
type Config struct {
	CFAccountID        string
	CFToken            string
	BuiltinModel       string
	DailyLimit         int
	AllowCustomBaseURL bool
	CFBaseURL          string
	AnthropicBaseURL   string
}

func (c Config) builtinAvailable() bool { return c.CFAccountID != "" && c.CFToken != "" }

func (c Config) builtinModel() string {
	if c.BuiltinModel != "" {
		return c.BuiltinModel
	}
	return DefaultBuiltinModel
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
	`"must_have":{"type":"boolean"},"evidence_ids":{"type":"array","items":{"type":"string"}}},` +
	`"required":["text","must_have","evidence_ids"]}}},"required":["summary","requirements"]}`)

var systemPrompt = `You compare a job description with a candidate's verified evidence.
1. Extract 3 to 12 concrete requirements from the job description. Set must_have to true for hard requirements and false for nice-to-haves.
2. For each requirement, list the IDs of evidence items that support it. Use only IDs from the provided evidence list. If nothing supports a requirement, return an empty list. Never invent facts, skills or IDs.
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
		m := s.Cfg.builtinModel()
		return &WorkersAI{BaseURL: s.Cfg.CFBaseURL, Account: s.Cfg.CFAccountID, Token: s.Cfg.CFToken, Model: m}, m, nil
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
	if c.Provider == "builtin" {
		if err := s.Count(ctx, ownerID); err != nil {
			return Match{}, err
		}
	}
	text, err := p.Complete(ctx, systemPrompt, userPrompt(j, ev), matchSchema)
	if err != nil {
		return Match{}, err
	}
	allowed := make(map[string]bool, len(ev))
	for _, it := range ev {
		allowed[it.ID] = true
	}
	m, err := ground(text, allowed)
	if err != nil {
		return Match{}, err
	}
	m.Provider, m.Model = c.Provider, model
	return m, nil
}

const today = "(now() at time zone 'utc')::date"

// Count records one built-in call for today, or fails when the daily limit is reached.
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
	st := Status{BuiltinAvailable: s.Cfg.builtinAvailable(), BuiltinModel: s.Cfg.builtinModel(),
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
func ground(text string, allowed map[string]bool) (Match, error) {
	text = Unfence(text)
	var raw struct {
		Summary      string `json:"summary"`
		Requirements []struct {
			Text        string   `json:"text"`
			MustHave    bool     `json:"must_have"`
			EvidenceIDs []string `json:"evidence_ids"`
		} `json:"requirements"`
	}
	if err := json.Unmarshal([]byte(text), &raw); err != nil {
		return Match{}, apperr.New(apperr.KindUpstream, "AI returned an unreadable answer")
	}
	m := Match{Summary: truncate(strings.TrimSpace(raw.Summary), maxSummary), Requirements: []Requirement{}}
	matched := 0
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
			if allowed[id] && !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
		if len(ids) > 0 {
			matched++
		}
		m.Requirements = append(m.Requirements, Requirement{Text: t, MustHave: r.MustHave, EvidenceIDs: ids})
	}
	if n := len(m.Requirements); n > 0 {
		m.Score = int(math.Round(100 * float64(matched) / float64(n)))
	}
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
