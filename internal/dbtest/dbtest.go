// Package dbtest gives each test a fresh, migrated, throwaway Postgres database.
package dbtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/offerbase/offerbase/internal/db"
)

const defaultURL = "postgres://offerbase:offerbase@localhost:5432/postgres?sslmode=disable"

// New creates database offerbase_test_<hex>, migrates it and drops it when the test ends.
// Skips when Postgres is unreachable, unless CI is set (then it fails).
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	adminURL := os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" {
		adminURL = defaultURL
	}
	admin, err := db.Open(ctx, adminURL)
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("test database unreachable: %v", err)
		}
		t.Skipf("test database unreachable (start it with `docker compose up -d db`): %v", err)
	}
	b := make([]byte, 6)
	rand.Read(b)
	name := "offerbase_test_" + hex.EncodeToString(b)
	if _, err := admin.Exec(ctx, "create database "+name); err != nil {
		admin.Close()
		t.Fatalf("create test db: %v", err)
	}
	u, err := url.Parse(adminURL)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	u.Path = "/" + name
	pool, err := db.Open(ctx, u.String())
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() {
		pool.Close()
		admin.Exec(context.Background(), "drop database if exists "+name+" with (force)")
		admin.Close()
	})
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}
	return pool
}
