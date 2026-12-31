package dataarchive

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/config"
	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

func TestBuildArchive_AdminOnly(t *testing.T) {
	svc := NewService(nil, config.DatabaseConfig{}, nil)
	farmID := uuid.New()
	userID := uuid.New()

	_, err := svc.BuildArchive(context.Background(), middleware.Principal{
		UserID: userID,
		FarmID: farmID,
		Role:   constants.RoleOperator,
	}, "req-1")
	if err != apperrors.ErrPermissionDenied {
		t.Fatalf("expected permission denied, got %v", err)
	}
}
