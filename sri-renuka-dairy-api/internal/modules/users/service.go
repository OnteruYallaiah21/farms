package users

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/modules/roles"
	"sri-renuka-dairy-api/internal/platform/security"
	"sri-renuka-dairy-api/internal/shared/constants"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
	"sri-renuka-dairy-api/internal/shared/pagination"
)

type TransactionRunner interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type Service struct {
	repository Repository
	roles      *roles.Service
	audit      *audit.Service
	tx         TransactionRunner
}

func NewService(repository Repository, roleService *roles.Service, auditService *audit.Service, tx TransactionRunner) *Service {
	return &Service{repository: repository, roles: roleService, audit: auditService, tx: tx}
}

func (s *Service) LoadPrincipal(ctx context.Context, userID uuid.UUID) (middleware.Principal, error) {
	user, err := s.repository.GetByIDGlobal(ctx, userID)
	if err != nil {
		return middleware.Principal{}, err
	}
	permissions, err := s.roles.PermissionsForRole(ctx, user.Role)
	if err != nil {
		return middleware.Principal{}, err
	}
	return middleware.Principal{
		UserID:             user.ID,
		FarmID:             user.FarmID,
		Username:           user.Username,
		Role:               user.Role,
		Status:             user.Status,
		MustChangePassword: user.MustChangePassword,
		Permissions:        permissions,
	}, nil
}

func (s *Service) GetByUsername(ctx context.Context, username string) (User, error) {
	return s.repository.GetByUsername(ctx, strings.TrimSpace(username))
}

func (s *Service) GetByLogin(ctx context.Context, login string) (User, error) {
	return s.repository.GetByLogin(ctx, strings.TrimSpace(login))
}

func (s *Service) Get(ctx context.Context, actor middleware.Principal, userID uuid.UUID) (User, error) {
	if actor.UserID != userID && !middleware.HasPermission(actor, constants.PermissionUsersRead) && !middleware.HasPermission(actor, constants.PermissionUsersManage) {
		return User{}, apperrors.ErrPermissionDenied
	}
	return s.repository.GetByID(ctx, actor.FarmID, userID)
}

func (s *Service) List(ctx context.Context, farmID uuid.UUID, params pagination.Params) ([]User, pagination.Meta, error) {
	users, total, err := s.repository.List(ctx, farmID, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	return users, pagination.NewMeta(params, total), nil
}

func (s *Service) Create(ctx context.Context, actor middleware.Principal, req CreateUserRequest, requestID string) (User, error) {
	role, err := s.roles.RoleByName(ctx, req.Role)
	if err != nil {
		return User{}, err
	}
	hash, err := security.HashPassword(req.Password)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}
	email := normalizeEmail(req.Email)
	username := strings.ToLower(strings.TrimSpace(req.Username))
	if username == "" {
		username = deriveUsername(email)
	}
	user := User{
		ID:                 uuid.New(),
		FarmID:             actor.FarmID,
		Username:           username,
		Email:              email,
		PasswordHash:       hash,
		DisplayName:        strings.TrimSpace(req.DisplayName),
		Phone:              normalizePhone(req.Phone),
		Status:             constants.StatusActive,
		Role:               role.Name,
		MustChangePassword: true,
		CreatedBy:          &actor.UserID,
		CreatedAt:          time.Now().UTC(),
		Version:            1,
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repository.Create(ctx, user); err != nil {
			return err
		}
		if err := s.repository.AssignRole(ctx, user.ID, role.ID); err != nil {
			return err
		}
		if err := s.repository.AddMembership(ctx, user.ID, actor.FarmID); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "users",
			Action:       "create_user",
			ResourceType: "user",
			ResourceID:   &user.ID,
			UpdatedValues: map[string]any{
				"username": user.Username,
				"email":    user.Email,
				"role":     user.Role,
			},
			RequestID: requestID,
		})
	})
	if err != nil {
		return User{}, err
	}
	return user, nil
}

func (s *Service) Update(ctx context.Context, actor middleware.Principal, userID uuid.UUID, req UpdateUserRequest, requestID string) (User, error) {
	current, err := s.repository.GetByID(ctx, actor.FarmID, userID)
	if err != nil {
		return User{}, err
	}
	if current.Version != req.Version {
		return User{}, ErrStaleUserVersion
	}
	if req.Role != nil && actor.UserID == userID {
		return User{}, ErrCannotChangeOwnRole
	}
	previous := ToResponse(current)
	if req.DisplayName != nil {
		current.DisplayName = strings.TrimSpace(*req.DisplayName)
	}
	if req.Phone != nil {
		current.Phone = normalizePhone(*req.Phone)
	}
	if req.Status != nil {
		current.Status = *req.Status
	}
	now := time.Now().UTC()
	current.UpdatedBy = &actor.UserID
	current.UpdatedAt = &now

	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repository.Update(ctx, current); err != nil {
			return err
		}
		if req.Role != nil && *req.Role != current.Role {
			role, err := s.roles.RoleByName(ctx, *req.Role)
			if err != nil {
				return err
			}
			if err := s.repository.ReplaceRole(ctx, current.ID, role.ID); err != nil {
				return err
			}
			current.Role = role.Name
		}
		updated, err := s.repository.GetByID(ctx, actor.FarmID, userID)
		if err != nil {
			return err
		}
		current = updated
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:         &actor.FarmID,
			UserID:         &actor.UserID,
			Module:         "users",
			Action:         "update_user",
			ResourceType:   "user",
			ResourceID:     &userID,
			PreviousValues: previous,
			UpdatedValues:  ToResponse(updated),
			RequestID:      requestID,
		})
	})
	if err != nil {
		return User{}, err
	}
	return current, nil
}

func (s *Service) ChangePassword(
	ctx context.Context,
	actor middleware.Principal,
	currentPassword, newPassword, requestID string,
) (User, error) {
	current, err := s.repository.GetByID(ctx, actor.FarmID, actor.UserID)
	if err != nil {
		return User{}, err
	}
	if strings.TrimSpace(newPassword) == strings.TrimSpace(currentPassword) {
		return User{}, apperrors.Validation("New password must be different from the current password", nil)
	}
	ok, err := security.VerifyPassword(currentPassword, current.PasswordHash)
	if err != nil || !ok {
		return User{}, ErrInvalidPassword
	}
	hash, err := security.HashPassword(newPassword)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}
	now := time.Now().UTC()
	current.PasswordHash = hash
	current.MustChangePassword = false
	current.UpdatedBy = &actor.UserID
	current.UpdatedAt = &now
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repository.UpdatePassword(ctx, current); err != nil {
			return err
		}
		updated, err := s.repository.GetByID(ctx, actor.FarmID, actor.UserID)
		if err != nil {
			return err
		}
		current = updated
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "auth",
			Action:       "change_password",
			ResourceType: "user",
			ResourceID:   &actor.UserID,
			RequestID:    requestID,
		})
	})
	if err != nil {
		return User{}, err
	}
	return current, nil
}
