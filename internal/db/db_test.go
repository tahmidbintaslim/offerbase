package db_test

import (
	"context"
	"testing"

	"github.com/offerbase/offerbase/internal/db"
	"github.com/offerbase/offerbase/internal/dbtest"
)

func TestMigrateIsIdempotent(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	var n int
	if err := pool.QueryRow(ctx, "select count(*) from schema_migrations").Scan(&n); err != nil || n != 2 {
		t.Fatalf("schema_migrations count = %d, err %v; want 2 (one per migration file)", n, err)
	}
	if err := pool.QueryRow(ctx, "select count(*) from pg_extension where extname='vector'").Scan(&n); err != nil || n != 1 {
		t.Fatalf("vector extension count = %d, err %v; want 1", n, err)
	}
}
