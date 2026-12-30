package users

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/pagination"
	"sri-renuka-dairy-api/tests/testhelpers"
)

func TestPostgres_GetByID_FarmIsolation(t *testing.T) {
	pool := testhelpers.OpenTestDB(t)
	testhelpers.ResetAndSeed(t, pool)
	repo := NewPostgresRepository(pool)

	adminID := uuid.MustParse("22222222-2222-2222-2222-222222222221")
	farmID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	got, err := repo.GetByID(context.Background(), farmID, adminID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Username != "admin" {
		t.Fatalf("username = %s", got.Username)
	}
	if _, err := repo.GetByID(context.Background(), uuid.New(), adminID); err != ErrUserNotFound {
		t.Fatalf("err = %v", err)
	}
}

func TestPostgres_ListUsers_Paginates(t *testing.T) {
	pool := testhelpers.OpenTestDB(t)
	testhelpers.ResetAndSeed(t, pool)
	repo := NewPostgresRepository(pool)
	users, total, err := repo.List(context.Background(), uuid.MustParse("11111111-1111-1111-1111-111111111111"), pagination.Params{Page: 1, PageSize: 2, Offset: 0})
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(users) != 2 {
		t.Fatalf("total=%d len=%d", total, len(users))
	}
}
