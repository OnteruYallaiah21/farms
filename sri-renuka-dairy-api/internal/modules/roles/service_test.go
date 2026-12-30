package roles

import (
	"context"
	"testing"

	"github.com/google/uuid"

	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

type memRepo struct{}

func (memRepo) ListRoles(context.Context) ([]Role, error) {
	return []Role{{ID: uuid.New(), Name: "ADMIN", Description: "Farm administrator"}}, nil
}
func (memRepo) ListPermissions(context.Context) ([]Permission, error) {
	return []Permission{{ID: uuid.New(), Code: "users.manage", Description: "Manage user accounts"}}, nil
}
func (memRepo) PermissionsForRole(_ context.Context, roleName string) ([]string, error) {
	if roleName == "ADMIN" {
		return []string{"users.manage", "farms.read"}, nil
	}
	return []string{"farms.read"}, nil
}
func (memRepo) RoleByName(_ context.Context, name string) (Role, error) {
	if name != "ADMIN" && name != "WORKER" {
		return Role{}, apperrors.ErrNotFound
	}
	return Role{ID: uuid.New(), Name: name}, nil
}
func (memRepo) RoleByUserID(context.Context, uuid.UUID) (Role, error) {
	return Role{Name: "ADMIN"}, nil
}

func TestPermissionsForRole_AdminIncludesManage(t *testing.T) {
	service := NewService(memRepo{})
	got, err := service.PermissionsForRole(context.Background(), "ADMIN")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got["users.manage"]; !ok {
		t.Fatal("expected users.manage")
	}
}

func TestRoleByName_Unknown(t *testing.T) {
	service := NewService(memRepo{})
	if _, err := service.RoleByName(context.Background(), "UNKNOWN"); err == nil {
		t.Fatal("expected not found")
	}
}
