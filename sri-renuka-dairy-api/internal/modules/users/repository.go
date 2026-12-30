package users

import (
	"context"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/pagination"
)

type Repository interface {
	Create(ctx context.Context, user User) error
	AssignRole(ctx context.Context, userID, roleID uuid.UUID) error
	ReplaceRole(ctx context.Context, userID, roleID uuid.UUID) error
	AddMembership(ctx context.Context, userID, farmID uuid.UUID) error
	GetByID(ctx context.Context, farmID, userID uuid.UUID) (User, error)
	GetByUsername(ctx context.Context, username string) (User, error)
	GetByLogin(ctx context.Context, login string) (User, error)
	UpdatePassword(ctx context.Context, user User) error
	GetByIDGlobal(ctx context.Context, userID uuid.UUID) (User, error)
	List(ctx context.Context, farmID uuid.UUID, params pagination.Params) ([]User, int, error)
	Update(ctx context.Context, user User) error
}
