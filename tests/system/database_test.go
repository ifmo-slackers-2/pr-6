//go:build system

package system_test

import (
	"context"
	"crypto/rand"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type evaluationRecord struct {
	ApplicantID string
	Decision    string
	Reasons     []string
}

func openTestDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Fatal("TEST_DATABASE_URL is required for system tests")
	}

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse test database config: %v", err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	admin, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(admin.Close)

	schema := "system_" + strings.ToLower(rand.Text())

	schemaIdentifier := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schemaIdentifier); err != nil {
		t.Fatalf("create test schema: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if _, err := admin.Exec(cleanupCtx, "DROP SCHEMA "+schemaIdentifier+" CASCADE"); err != nil {
			t.Errorf("drop test schema: %v", err)
		}
	})

	testConfig := config.Copy()
	testConfig.ConnConfig.RuntimeParams["search_path"] = schema

	db, err := pgxpool.NewWithConfig(ctx, testConfig)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(db.Close)

	migration, err := os.ReadFile("../../migrations/001_create_evaluation_history.sql")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(ctx, string(migration)); err != nil {
		t.Fatalf("apply history migration: %v", err)
	}

	return db
}

func readHistory(t *testing.T, db *pgxpool.Pool, applicationID string) []evaluationRecord {
	t.Helper()

	const query = `
		SELECT applicant_id, decision, reasons
		FROM evaluation_history
		WHERE application_id = $1
		ORDER BY id
	`

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	rows, err := db.Query(ctx, query, applicationID)
	if err != nil {
		t.Fatal(err)
	}

	records, err := pgx.CollectRows(rows, pgx.RowToStructByPos[evaluationRecord])
	if err != nil {
		t.Fatal(err)
	}

	return records
}
