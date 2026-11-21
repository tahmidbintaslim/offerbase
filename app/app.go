// Package app is the serverless entry for the Offerbase API (used by api/index.go on Vercel).
// It lives outside internal/ because Vercel compiles the function as a separate module.
package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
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
	pcfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, errors.New("DATABASE_URL is not a valid Postgres URL")
	}
	// Serverless: few connections per instance; Neon's pooled endpoint does the fan-in.
	if !strings.Contains(url, "pool_max_conns") {
		pcfg.MaxConns = 3
	}
	pool, err := db.OpenConfig(ctx, pcfg)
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

// Serve handles one request, starting the app on first use.
func Serve(w http.ResponseWriter, r *http.Request) {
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
