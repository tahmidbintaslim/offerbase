package server_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/offerbase/offerbase/internal/ai"
	"github.com/offerbase/offerbase/internal/apperr"
	"github.com/offerbase/offerbase/internal/server"
)

func TestBuiltinIgnoresLegacyGeminiConfig(t *testing.T) {
	t.Setenv("OFFERBASE_GEMINI_API_KEY", "synthetic-key-not-for-use")
	t.Setenv("GEMINI_API_KEY", "another-synthetic-key")
	t.Setenv("OFFERBASE_CF_ACCOUNT_ID", "")
	t.Setenv("OFFERBASE_CF_AI_TOKEN", "")
	t.Setenv("OFFERBASE_AI_DAILY_LIMIT", "20")

	cfg, err := server.ConfigFromEnv(nil)
	if err != nil {
		t.Fatal(err)
	}
	svc := &ai.Service{Cfg: cfg.AI}
	choice := ai.Choice{Provider: "builtin"}
	var appErr *apperr.Error
	if _, _, err = svc.Provider(choice); !errors.As(err, &appErr) || appErr.Kind != apperr.KindUnavailable {
		t.Fatalf("legacy Gemini keys must not configure built-in AI: %v", err)
	}

	const synthetic = "Synthetic résumé: applicant@example.invalid"
	var requests atomic.Int32
	cf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer cf.Close()

	t.Setenv("OFFERBASE_CF_ACCOUNT_ID", "account")
	t.Setenv("OFFERBASE_CF_AI_TOKEN", "mock-workers-token")
	cfg, err = server.ConfigFromEnv(nil)
	if err != nil {
		t.Fatal(err)
	}
	cfg.AI.CFBaseURL = cf.URL
	svc.Cfg = cfg.AI
	p, _, err := svc.Provider(choice)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := p.(*ai.WorkersAI); !ok {
		t.Fatalf("built-in input must go only to Workers AI, got %T", p)
	}
	_, err = p.Complete(context.Background(), "Check this synthetic résumé.", synthetic, nil)
	if !errors.As(err, &appErr) || appErr.Kind != apperr.KindRateLimited || !strings.Contains(err.Error(), "out of capacity") {
		t.Fatalf("expected the existing capacity error, got %v", err)
	}
	if got := requests.Load(); got != 1 {
		t.Fatalf("expected one Workers AI request, got %d", got)
	}
}
