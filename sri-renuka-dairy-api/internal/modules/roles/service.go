package roles

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) ListRoles(ctx context.Context) ([]Role, error) {
	roles, err := s.repository.ListRoles(ctx)
	if err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	return roles, nil
}

func (s *Service) ListPermissions(ctx context.Context) ([]Permission, error) {
	permissions, err := s.repository.ListPermissions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list permissions: %w", err)
	}
	return permissions, nil
}

func (s *Service) PermissionsForRole(ctx context.Context, roleName string) (map[string]struct{}, error) {
	codes, err := s.repository.PermissionsForRole(ctx, roleName)
	if err != nil {
		return nil, err
	}
	set := make(map[string]struct{}, len(codes))
	for _, code := range codes {
		set[code] = struct{}{}
	}
	return set, nil
}

func (s *Service) RoleByUserID(ctx context.Context, userID uuid.UUID) (Role, error) {
	return s.repository.RoleByUserID(ctx, userID)
}

func (s *Service) RoleByName(ctx context.Context, name string) (Role, error) {
	return s.repository.RoleByName(ctx, name)
}
