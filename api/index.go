// Package handler is the Vercel Go function that serves the Offerbase API (/api/*).
// The web UI is served by Vercel as static files; see vercel.json.
package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/offerbase/offerbase/internal/db"
	"github.com/offerbase/offerbase/internal/httpx"
	"github.com/offerbase/offerbase/internal/server"
)

var (
	mu  sync.Mutex
	app http.Handler
)

func setup() (http.Handler, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return nil, errors.New("DATABASE_URL is required")
	}
	// Serverless: few connections per instance; Neon's pooled endpoint does the fan-in.
	if !strings.Contains(url, "pool_max_conns") {
		sep := "?"
		if strings.Contains(url, "?") {
			sep = "&"
		}
		url += sep + "pool_max_conns=3"
	}
	pool, err := db.Open(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := db.Migrate(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}
	cfg, err := server.ConfigFromEnv(pool)
	if err != nil {
		pool.Close()
		return nil, err
	}
	h, _, err := server.New(cfg)
	return h, err
}

// Handler is the function entrypoint.
func Handler(w http.ResponseWriter, r *http.Request) {
	// Like sync.Once, but a failed start (e.g. Neon waking up) is retried on the next request.
	mu.Lock()
	if app == nil {
		h, err := setup()
		if err != nil {
			mu.Unlock()
			slog.Error("offerbase init failed", "err", err)
			httpx.JSON(w, http.StatusServiceUnavailable, map[string]string{"error": "service unavailable"})
			return
		}
		app = h
	}
	h := app
	mu.Unlock()
	h.ServeHTTP(w, r)
}
