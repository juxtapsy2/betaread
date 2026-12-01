package migrate

import (
	"context"
	"io/fs"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"betaread/backend/migrations"
)

func TestEmbeddedMigrationsFollowNamingConvention(t *testing.T) {
	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		t.Fatalf("read embedded migrations: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("no embedded migrations found")
	}
	for _, entry := range entries {
		if !migrationNamePattern.MatchString(entry.Name()) {
			t.Errorf("migration %q does not match NNNN_snake_case.sql", entry.Name())
		}
	}
}

func TestUpAppliesPendingMigrationsIdempotently(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping migration integration test")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}

	reset := `DROP TABLE IF EXISTS schema_migrations`
	if _, err := pool.Exec(ctx, reset); err != nil {
		t.Fatalf("reset history table: %v", err)
	}

	if err := Up(ctx, pool); err != nil {
		t.Fatalf("first Up() = %v", err)
	}
	if err := Up(ctx, pool); err != nil {
		t.Fatalf("second Up() = %v", err)
	}

	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM schema_migrations").Scan(&count); err != nil {
		t.Fatalf("count applied: %v", err)
	}
	if count == 0 {
		t.Error("no migration versions recorded after Up()")
	}
}
