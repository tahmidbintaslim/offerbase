// Package ai maps job requirements to the candidate's verified evidence through an AI provider (ADR-0008).
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/offerbase/offerbase/internal/apperr"
)

// Provider sends one system+user prompt and returns the model's text answer (expected to be JSON).
type Provider interface {
	Complete(ctx context.Context, system, user string, schema json.RawMessage) (string, error)
}

const (
	DefaultBuiltinModel   = "@cf/meta/llama-3.3-70b-instruct-fp8-fast"
	DefaultGeminiModel    = "gemini-3.1-flash-lite"
	DefaultAnthropicModel = "claude-haiku-4-5"
	DefaultOpenAIModel    = "gpt-4o-mini"
	DefaultOpenAIBase     = "https://api.openai.com/v1"
	cloudflareBase        = "https://api.cloudflare.com/client/v4"
	anthropicBase         = "https://api.anthropic.com"
	geminiBase            = "https://generativelanguage.googleapis.com/v1beta/openai"
	maxTokens             = 4096
	maxResponseBytes      = 2 << 20
)

var httpClient = &http.Client{Timeout: 60 * time.Second}

func providerErr(msg string) error { return apperr.New(apperr.KindUpstream, "AI provider error: "+msg) }

// post sends body as JSON and decodes a 2xx answer into out. Errors never contain key, prompt or answer text.
// A 503 (provider briefly overloaded, common on free tiers) is retried once.
func post(ctx context.Context, url, key string, hdr map[string]string, body, out any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("encode AI request: %w", err)
	}
	status, raw, err := send(ctx, url, hdr, b)
	if err == nil && status == http.StatusServiceUnavailable {
		select {
		case <-ctx.Done():
		case <-time.After(retryDelay):
			status, raw, err = send(ctx, url, hdr, b)
		}
	}
	if err != nil {
		return err
	}
	if status == http.StatusTooManyRequests {
		// Quota or rate limit at the provider (for the free AI: our daily capacity). Don't relay their upsell text.
		return apperr.New(apperr.KindRateLimited, "The AI service is out of capacity right now. Try again later, or use your own key in Settings.")
	}
	if status/100 != 2 {
		return providerErr(statusMessage(status, raw, key))
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return providerErr("unexpected response format")
	}
	return nil
}

var retryDelay = 2 * time.Second

func send(ctx context.Context, url string, hdr map[string]string, b []byte) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return 0, nil, providerErr("invalid provider URL")
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, nil, providerErr("request failed or timed out")
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return 0, nil, providerErr("reading the response failed")
	}
	if len(raw) > maxResponseBytes {
		return 0, nil, providerErr("response too large")
	}
	return resp.StatusCode, raw, nil
}

// statusMessage is "<code> <text>" plus the provider's own short message, with the key redacted.
func statusMessage(code int, raw []byte, key string) string {
	s := fmt.Sprintf("%d %s", code, http.StatusText(code))
	if code == http.StatusUnauthorized || code == http.StatusForbidden {
		return s + " (check your key)" // providers echo (masked) keys in auth errors; never relay them
	}
	var e struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	json.Unmarshal(raw, &e)
	msg := e.Error.Message
	if msg == "" && len(e.Errors) > 0 {
		msg = e.Errors[0].Message
	}
	if key != "" {
		msg = strings.ReplaceAll(msg, key, "[redacted]")
	}
	if r := []rune(msg); len(r) > 200 {
		msg = string(r[:200]) + "…"
	}
	if msg != "" {
		s += ": " + msg
	}
	return s
}

func messages(system, user string) []map[string]string {
	return []map[string]string{{"role": "system", "content": system}, {"role": "user", "content": user}}
}

// WorkersAI is Cloudflare Workers AI, the free built-in provider.
type WorkersAI struct{ BaseURL, Account, Token, Model string }

func (c *WorkersAI) Complete(ctx context.Context, system, user string, schema json.RawMessage) (string, error) {
	base := c.BaseURL
	if base == "" {
		base = cloudflareBase
	}
	var out struct {
		Success bool `json:"success"`
		Result  struct {
			Response json.RawMessage `json:"response"`
		} `json:"result"`
	}
	err := post(ctx, base+"/accounts/"+c.Account+"/ai/run/"+c.Model, c.Token,
		map[string]string{"Authorization": "Bearer " + c.Token},
		map[string]any{"messages": messages(system, user), "max_tokens": maxTokens,
			"response_format": map[string]any{"type": "json_schema", "json_schema": schema}}, &out)
	if err != nil {
		return "", err
	}
	if !out.Success {
		return "", providerErr("request was not successful")
	}
	// JSON mode returns response as an object; plain text generation returns a string.
	var s string
	if json.Unmarshal(out.Result.Response, &s) == nil {
		return s, nil
	}
	if len(out.Result.Response) == 0 || string(out.Result.Response) == "null" {
		return "", providerErr("empty answer")
	}
	return string(out.Result.Response), nil
}

// Anthropic is the Anthropic Messages API with the user's own key.
type Anthropic struct{ BaseURL, Key, Model string }

func (c *Anthropic) Complete(ctx context.Context, system, user string, _ json.RawMessage) (string, error) {
	base := c.BaseURL
	if base == "" {
		base = anthropicBase
	}
	var out struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	err := post(ctx, base+"/v1/messages", c.Key,
		map[string]string{"x-api-key": c.Key, "anthropic-version": "2023-06-01"},
		map[string]any{"model": c.Model, "max_tokens": maxTokens, "system": system,
			"messages": []map[string]string{{"role": "user", "content": user}}}, &out)
	if err != nil {
		return "", err
	}
	for _, b := range out.Content {
		if b.Type == "text" {
			return b.Text, nil
		}
	}
	return "", providerErr("empty answer")
}

// fallback asks each provider in turn until one answers, e.g. when the first is out of free capacity.
type fallback []Provider

func (f fallback) Complete(ctx context.Context, system, user string, schema json.RawMessage) (text string, err error) {
	for _, p := range f {
		if text, err = p.Complete(ctx, system, user, schema); err == nil {
			return text, nil
		}
	}
	return "", err
}

// OpenAI is any OpenAI-compatible chat completions API with the user's own key.
type OpenAI struct{ BaseURL, Key, Model string }

func (c *OpenAI) Complete(ctx context.Context, system, user string, _ json.RawMessage) (string, error) {
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	err := post(ctx, strings.TrimRight(c.BaseURL, "/")+"/chat/completions", c.Key,
		map[string]string{"Authorization": "Bearer " + c.Key},
		map[string]any{"model": c.Model, "messages": messages(system, user),
			"response_format": map[string]string{"type": "json_object"}}, &out)
	if err != nil {
		return "", err
	}
	if len(out.Choices) == 0 || out.Choices[0].Message.Content == "" {
		return "", providerErr("empty answer")
	}
	return out.Choices[0].Message.Content, nil
}
