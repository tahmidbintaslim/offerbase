// Command offerbase-mcp serves one user's Offerbase data to an MCP client over stdio.
//
//	claude mcp add offerbase -e DATABASE_URL=... -- offerbase-mcp -user you@example.com
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/offerbase/offerbase/internal/apperr"
	"github.com/offerbase/offerbase/internal/applications"
	"github.com/offerbase/offerbase/internal/auth"
	"github.com/offerbase/offerbase/internal/db"
	"github.com/offerbase/offerbase/internal/evidence"
	"github.com/offerbase/offerbase/internal/jobs"
	"github.com/offerbase/offerbase/internal/mcpserver"
	"github.com/offerbase/offerbase/internal/profile"
)

func main() {
	// stdout carries the MCP protocol; all logs go to stderr.
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "offerbase-mcp:", err)
		os.Exit(1)
	}
}

func run() error {
	user := flag.String("user", os.Getenv("OFFERBASE_USER"), "email of the Offerbase user to serve (or OFFERBASE_USER)")
	flag.Parse()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" || *user == "" {
		return errors.New("DATABASE_URL and -user (or OFFERBASE_USER) are required")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	u, err := (&auth.Service{Pool: pool}).UserByEmail(ctx, *user)
	if errors.Is(err, apperr.ErrNotFound) {
		return fmt.Errorf("no user with email %s", *user)
	}
	if err != nil {
		return err
	}
	js := &jobs.Service{Pool: pool}
	srv := mcpserver.New(mcpserver.Services{
		Profile:      &profile.Service{Pool: pool},
		Evidence:     &evidence.Service{Pool: pool},
		Jobs:         js,
		Applications: &applications.Service{Pool: pool, Jobs: js},
	}, u.ID)
	return srv.Run(ctx, &mcp.StdioTransport{})
}
