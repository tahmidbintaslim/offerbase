// Command offerbase runs the Offerbase HTTP API.
package main

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/offerbase/offerbase/internal/db"
	"github.com/offerbase/offerbase/internal/server"
	"github.com/offerbase/offerbase/web"
)

func main() {
	if err := run(); err != nil {
		slog.Error("offerbase stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	addr := os.Getenv("OFFERBASE_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	pool, err := db.Open(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		return err
	}

	ui, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		return err
	}
	cfg, err := server.ConfigFromEnv(pool)
	if err != nil {
		return err
	}
	cfg.Web = ui
	h, _, err := server.New(cfg)
	if err != nil {
		return err
	}
	srv := newServer(addr, h)
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	slog.Info("offerbase listening", "addr", addr)

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func newServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute, // a 5 MB resume upload on a slow link
		// Above the slowest route: a match makes two AI calls of up to 122s each (60s, retried once on 503).
		WriteTimeout: 5 * time.Minute,
		IdleTimeout:  2 * time.Minute,
	}
}
