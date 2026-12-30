package testhelpers

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/platform/database"
	"sri-renuka-dairy-api/internal/platform/security"
)

const testDatabaseName = "dairy_management_test"

func DatabaseURL() string {
	if value := os.Getenv("TEST_DATABASE_URL"); value != "" {
		return value
	}
	return "postgres://dfms@127.0.0.1:5433/" + testDatabaseName + "?sslmode=disable"
}

func OpenTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		if err := ensureLocalTestDatabase(); err != nil {
			t.Skipf("test database unavailable: %v", err)
		}
		dsn = DatabaseURL()
	}
	if err := migrateUp(dsn); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := database.NewPool(ctx, dsn)
	if err != nil {
		t.Skipf("test database unavailable: %v", err)
	}
	if _, err := pool.Exec(ctx, `SELECT pg_advisory_lock(874213)`); err != nil {
		pool.Close()
		t.Fatalf("lock test database: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `SELECT pg_advisory_unlock(874213)`)
		pool.Close()
	})
	return pool
}

func ResetAndSeed(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	_, err := pool.Exec(ctx, `
		TRUNCATE audit_logs, refresh_tokens, user_farm_memberships, user_roles, users, farms RESTART IDENTITY CASCADE
	`)
	if err != nil {
		t.Fatalf("truncate test tables: %v", err)
	}

	adminHash := MustHash(t, "Admin123!")
	operatorHash := MustHash(t, "Operator123!")
	workerHash := MustHash(t, "Worker123!")

	_, err = pool.Exec(ctx, `
		INSERT INTO farms (id, name, code, timezone, status, created_at, version)
		VALUES ('11111111-1111-1111-1111-111111111111', 'Sri Renuka Dairy', 'SRD', 'Asia/Kolkata', 'ACTIVE', NOW(), 1)
	`)
	if err != nil {
		t.Fatalf("seed farm: %v", err)
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO users (id, farm_id, username, email, password_hash, display_name, status, must_change_password, created_at, version)
		VALUES
		  ('22222222-2222-2222-2222-222222222221', '11111111-1111-1111-1111-111111111111', 'admin', 'admin@sri-renuka.local', $1, 'Farm Admin', 'ACTIVE', FALSE, NOW(), 1),
		  ('22222222-2222-2222-2222-222222222222', '11111111-1111-1111-1111-111111111111', 'operator', 'operator@sri-renuka.local', $2, 'Milk Operator', 'ACTIVE', FALSE, NOW(), 1),
		  ('22222222-2222-2222-2222-222222222223', '11111111-1111-1111-1111-111111111111', 'worker', 'worker@sri-renuka.local', $3, 'Dairy staff', 'ACTIVE', FALSE, NOW(), 1)
	`, adminHash, operatorHash, workerHash)
	if err != nil {
		t.Fatalf("seed users: %v", err)
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO user_roles (user_id, role_id) VALUES
		  ('22222222-2222-2222-2222-222222222221', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa1'),
		  ('22222222-2222-2222-2222-222222222222', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa2'),
		  ('22222222-2222-2222-2222-222222222223', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa3')
	`)
	if err != nil {
		t.Fatalf("seed roles: %v", err)
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO user_farm_memberships (user_id, farm_id) VALUES
		  ('22222222-2222-2222-2222-222222222221', '11111111-1111-1111-1111-111111111111'),
		  ('22222222-2222-2222-2222-222222222222', '11111111-1111-1111-1111-111111111111'),
		  ('22222222-2222-2222-2222-222222222223', '11111111-1111-1111-1111-111111111111')
	`)
	if err != nil {
		t.Fatalf("seed memberships: %v", err)
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO sheds (id, farm_id, name, kind, status, created_at) VALUES
		  ('33333333-3333-3333-3333-333333333331', '11111111-1111-1111-1111-111111111111', 'Isolation pen 1', 'PEN', 'ACTIVE', NOW()),
		  ('33333333-3333-3333-3333-333333333332', '11111111-1111-1111-1111-111111111111', 'Main shed', 'SHED', 'ACTIVE', NOW())
	`)
	if err != nil {
		t.Fatalf("seed sheds: %v", err)
	}
}

var (
	hashMu    sync.Mutex
	hashCache = map[string]string{}
)

func MustHash(t *testing.T, password string) string {
	t.Helper()
	hashMu.Lock()
	defer hashMu.Unlock()
	if hash, ok := hashCache[password]; ok {
		return hash
	}
	hash, err := security.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	hashCache[password] = hash
	return hash
}

func ModuleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found")
		}
		dir = parent
	}
}

func ensureLocalTestDatabase() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, "postgres://dfms@127.0.0.1:5433/postgres?sslmode=disable")
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	var exists bool
	if err := conn.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)`, testDatabaseName).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	_, err = conn.Exec(ctx, "CREATE DATABASE "+testDatabaseName)
	return err
}

func migrateUp(dsn string) error {
	root, err := ModuleRoot()
	if err != nil {
		return err
	}
	migrator, err := migrate.New("file://"+filepath.Join(root, "database/migrations"), dsn)
	if err != nil {
		return err
	}
	defer migrator.Close()
	if err := migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}
