package farms

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/pagination"
	"sri-renuka-dairy-api/tests/testhelpers"
)

func TestPostgres_ListForUser_Membership(t *testing.T) {
	pool := testhelpers.OpenTestDB(t)
	testhelpers.ResetAndSeed(t, pool)
	repo := NewPostgresRepository(pool)
	farms, total, err := repo.ListForUser(context.Background(), uuid.MustParse("22222222-2222-2222-2222-222222222221"), pagination.Params{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(farms) != 1 || farms[0].Code != "SRD" {
		t.Fatalf("farms=%v total=%d", farms, total)
	}
}

func TestPostgres_IsMember_UnknownUser(t *testing.T) {
	pool := testhelpers.OpenTestDB(t)
	testhelpers.ResetAndSeed(t, pool)
	repo := NewPostgresRepository(pool)
	member, err := repo.IsMember(context.Background(), uuid.New(), uuid.MustParse("11111111-1111-1111-1111-111111111111"))
	if err != nil {
		t.Fatal(err)
	}
	if member {
		t.Fatal("expected unknown user to be rejected")
	}
}
