package farms

import (
	"context"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/pagination"
)

type Repository interface {
	Create(ctx context.Context, farm Farm) error
	GetByID(ctx context.Context, farmID uuid.UUID) (Farm, error)
	GetByCode(ctx context.Context, code string) (Farm, error)
	ListForUser(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]Farm, int, error)
	Update(ctx context.Context, farm Farm) error
	IsMember(ctx context.Context, userID, farmID uuid.UUID) (bool, error)
}
