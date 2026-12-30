package audit

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/pagination"
	"sri-renuka-dairy-api/tests/testhelpers"
)

func TestPostgres_AuditInsertAndList(t *testing.T) {
	pool := testhelpers.OpenTestDB(t)
	testhelpers.ResetAndSeed(t, pool)
	repo := NewPostgresRepository(pool)
	farmID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	userID := uuid.MustParse("22222222-2222-2222-2222-222222222221")
	entry := Entry{
		ID: uuid.New(), FarmID: &farmID, UserID: &userID, Module: "auth", Action: "login",
		ResourceType: "session", CreatedAt: time.Now().UTC(),
	}
	if err := repo.Insert(context.Background(), entry); err != nil {
		t.Fatal(err)
	}
	entries, total, err := repo.List(context.Background(), farmID, pagination.Params{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(entries) != 1 {
		t.Fatalf("total=%d len=%d", total, len(entries))
	}
}
