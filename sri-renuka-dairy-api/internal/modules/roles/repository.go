package roles

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	ListRoles(ctx context.Context) ([]Role, error)
	ListPermissions(ctx context.Context) ([]Permission, error)
	PermissionsForRole(ctx context.Context, roleName string) ([]string, error)
	RoleByName(ctx context.Context, name string) (Role, error)
	RoleByUserID(ctx context.Context, userID uuid.UUID) (Role, error)
}
