package dbtest

import (
	"cmp"
	"context"
	"crypto/rand"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/azuradara/notorgo/migrations"
)

const defaultURL = "postgres://notorgo:notorgo@localhost:5442/notorgo"

const addMailer = `
	WITH mailer AS (
		INSERT INTO mailers (name, config)
		VALUES ('test', '{"smtp": {"host": "127.0.0.1", "port": 1, "encryption": "none"}}')
		RETURNING mailers.id AS mailer_id
	)
	UPDATE settings SET
		transactional_mailer = mailer_id,
		transactional_from = 'Acme <hello@acme.test>',
		marketing_mailer = mailer_id,
		marketing_from = 'Acme news <news@acme.test>'
	FROM mailer`

func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := cmp.Or(os.Getenv("TEST_DATABASE_URL"), defaultURL)
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}

	cfg.ConnConfig.Database = createDatabase(t, url)
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(pool.Close)
	if err := migrations.Up(t.Context(), pool); err != nil {
		t.Fatal(err)
	}

	if _, err := pool.Exec(t.Context(), addMailer); err != nil {
		t.Fatal(err)
	}

	return pool
}

func Jobs(t *testing.T, pool *pgxpool.Pool) *river.Client[pgx.Tx] {
	t.Helper()
	jobs, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}

	return jobs
}

func createDatabase(t *testing.T, url string) string {
	t.Helper()
	admin, err := pgx.Connect(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}

	name := "test_" + strings.ToLower(rand.Text())
	if _, err := admin.Exec(t.Context(), "create database "+name); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		ctx := context.WithoutCancel(t.Context())
		_, _ = admin.Exec(ctx, "drop database "+name+" with (force)")
		_ = admin.Close(ctx)
	})
	return name
}
