package db_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"pmt-technical/internal/db"
)

func TestOpen_PostgresStatementTimeout(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL to test PostgreSQL storage")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	pool, err := db.Open(ctx, db.Config{
		URL:              databaseURL,
		ConnectTimeout:   3 * time.Second,
		StatementTimeout: 150 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	_, err = pool.Exec(ctx, `SELECT pg_sleep(2)`)
	var postgresErr *pgconn.PgError
	if !errors.As(err, &postgresErr) || postgresErr.Code != "57014" || ctx.Err() != nil {
		t.Fatalf("expected PostgreSQL to cancel the slow statement, got %v (context: %v)", err, ctx.Err())
	}
}
