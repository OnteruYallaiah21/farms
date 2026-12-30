package auth

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/platform/security"
	"sri-renuka-dairy-api/tests/testhelpers"
)

func TestPostgres_RefreshTokenLifecycle(t *testing.T) {
	pool := testhelpers.OpenTestDB(t)
	testhelpers.ResetAndSeed(t, pool)
	repo := NewPostgresRepository(pool)
	token := RefreshToken{
		ID:        uuid.New(),
		UserID:    uuid.MustParse("22222222-2222-2222-2222-222222222221"),
		TokenHash: security.HashRefreshToken("refresh-token-1"),
		ExpiresAt: time.Now().UTC().Add(time.Hour),
		CreatedAt: time.Now().UTC(),
	}
	if err := repo.InsertRefreshToken(context.Background(), token); err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetRefreshTokenByHash(context.Background(), token.TokenHash)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != token.ID {
		t.Fatalf("id = %s", got.ID)
	}
	if err := repo.RevokeRefreshToken(context.Background(), token.ID, nil); err != nil {
		t.Fatal(err)
	}
	got, err = repo.GetRefreshTokenByHash(context.Background(), token.TokenHash)
	if err != nil {
		t.Fatal(err)
	}
	if got.RevokedAt == nil {
		t.Fatal("expected token to be revoked")
	}
}
