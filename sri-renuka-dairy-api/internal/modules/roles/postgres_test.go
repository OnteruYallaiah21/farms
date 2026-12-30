package roles

import (
	"context"
	"testing"

	"sri-renuka-dairy-api/tests/testhelpers"
)

func TestPostgres_PermissionsForRole(t *testing.T) {
	pool := testhelpers.OpenTestDB(t)
	testhelpers.ResetAndSeed(t, pool)
	repo := NewPostgresRepository(pool)
	admin, err := repo.PermissionsForRole(context.Background(), "ADMIN")
	if err != nil {
		t.Fatal(err)
	}
	if !contains(admin, "users.manage") {
		t.Fatalf("admin permissions = %v", admin)
	}
	worker, err := repo.PermissionsForRole(context.Background(), "WORKER")
	if err != nil {
		t.Fatal(err)
	}
	if contains(worker, "users.manage") {
		t.Fatal("worker must not manage users")
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
