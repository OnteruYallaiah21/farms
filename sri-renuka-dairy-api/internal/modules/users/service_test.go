package users

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
	"sri-renuka-dairy-api/internal/shared/pagination"
)

type stubRepo struct {
	user User
}

func (s stubRepo) Create(context.Context, User) error                          { return nil }
func (s stubRepo) AssignRole(context.Context, uuid.UUID, uuid.UUID) error      { return nil }
func (s stubRepo) ReplaceRole(context.Context, uuid.UUID, uuid.UUID) error     { return nil }
func (s stubRepo) AddMembership(context.Context, uuid.UUID, uuid.UUID) error   { return nil }
func (s stubRepo) GetByID(context.Context, uuid.UUID, uuid.UUID) (User, error) { return s.user, nil }
func (s stubRepo) GetByUsername(context.Context, string) (User, error)         { return s.user, nil }
func (s stubRepo) GetByLogin(context.Context, string) (User, error)            { return s.user, nil }
func (s stubRepo) GetByIDGlobal(context.Context, uuid.UUID) (User, error)      { return s.user, nil }
func (s stubRepo) List(context.Context, uuid.UUID, pagination.Params) ([]User, int, error) {
	return nil, 0, nil
}
func (s stubRepo) Update(context.Context, User) error         { return nil }
func (s stubRepo) UpdatePassword(context.Context, User) error { return nil }

func TestGet_WorkerCannotReadOtherUsers(t *testing.T) {
	userID := uuid.New()
	actor := middleware.Principal{
		UserID:      uuid.New(),
		FarmID:      uuid.New(),
		Role:        constants.RoleWorker,
		Permissions: map[string]struct{}{constants.PermissionFarmsRead: {}},
	}
	svc := &Service{repository: stubRepo{user: User{ID: userID}}}
	_, err := svc.Get(context.Background(), actor, userID)
	if err != apperrors.ErrPermissionDenied {
		t.Fatalf("err = %v, want permission denied", err)
	}
}

func TestGet_UserCanReadSelf(t *testing.T) {
	userID := uuid.New()
	actor := middleware.Principal{
		UserID:      userID,
		FarmID:      uuid.New(),
		Role:        constants.RoleWorker,
		Permissions: map[string]struct{}{constants.PermissionFarmsRead: {}},
	}
	svc := &Service{repository: stubRepo{user: User{ID: userID, Username: "worker"}}}
	got, err := svc.Get(context.Background(), actor, userID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Username != "worker" {
		t.Fatalf("username = %s", got.Username)
	}
}
