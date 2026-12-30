package audit

import (
	"context"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/pagination"
)

type Repository interface {
	Insert(ctx context.Context, entry Entry) error
	List(ctx context.Context, farmID uuid.UUID, params pagination.Params) ([]Entry, int, error)
}
