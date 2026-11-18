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
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/offerbase/offerbase/internal/ai"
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
	var parties []string
	if v := os.Getenv("OFFERBASE_CLERK_AUTHORIZED_PARTIES"); v != "" {
		parties = strings.Split(v, ",")
	}
	limit := 20
	if v := os.Getenv("OFFERBASE_AI_DAILY_LIMIT"); v != "" {
		if limit, err = strconv.Atoi(v); err != nil || limit < 0 {
			return errors.New("OFFERBASE_AI_DAILY_LIMIT must be a non-negative integer")
		}
	}
	h, _, err := server.New(server.Config{
		Web:                    ui,
		Pool:                   pool,
		AllowSignup:            os.Getenv("OFFERBASE_ALLOW_SIGNUP") == "true",
		SecureCookies:          os.Getenv("OFFERBASE_SECURE_COOKIES") == "true",
		ClerkPublishableKey:    os.Getenv("OFFERBASE_CLERK_PUBLISHABLE_KEY"),
		ClerkAuthorizedParties: parties,
		AI: ai.Config{
			CFAccountID:        os.Getenv("OFFERBASE_CF_ACCOUNT_ID"),
			CFToken:            os.Getenv("OFFERBASE_CF_AI_TOKEN"),
			BuiltinModel:       os.Getenv("OFFERBASE_AI_BUILTIN_MODEL"),
			DailyLimit:         limit,
			AllowCustomBaseURL: os.Getenv("OFFERBASE_AI_ALLOW_CUSTOM_BASE_URL") == "true",
		},
	})
	if err != nil {
		return err
	}
	srv := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 10 * time.Second}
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
