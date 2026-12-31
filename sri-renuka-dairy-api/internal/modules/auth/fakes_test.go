package auth

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/modules/roles"
	"sri-renuka-dairy-api/internal/modules/users"
	"sri-renuka-dairy-api/internal/shared/constants"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
	"sri-renuka-dairy-api/internal/shared/pagination"
	"sri-renuka-dairy-api/tests/principals"
	"sri-renuka-dairy-api/tests/testhelpers"
)

type memRefreshRepo struct {
	mu     sync.Mutex
	tokens map[string]RefreshToken
}

func newMemRefreshRepo() *memRefreshRepo {
	return &memRefreshRepo{tokens: make(map[string]RefreshToken)}
}

func (m *memRefreshRepo) InsertRefreshToken(_ context.Context, token RefreshToken) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tokens[token.TokenHash] = token
	return nil
}

func (m *memRefreshRepo) GetRefreshTokenByHash(_ context.Context, hash string) (RefreshToken, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	token, ok := m.tokens[hash]
	if !ok {
		return RefreshToken{}, apperrors.ErrInvalidToken
	}
	return token, nil
}

func (m *memRefreshRepo) RevokeRefreshToken(_ context.Context, id uuid.UUID, replacedBy *uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	for hash, token := range m.tokens {
		if token.ID == id {
			token.RevokedAt = &now
			token.ReplacedBy = replacedBy
			m.tokens[hash] = token
		}
	}
	return nil
}

func (m *memRefreshRepo) RevokeAllForUser(_ context.Context, userID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	for hash, token := range m.tokens {
		if token.UserID == userID {
			token.RevokedAt = &now
			m.tokens[hash] = token
		}
	}
	return nil
}

type userRepo struct {
	user users.User
}

func (u userRepo) Create(context.Context, users.User) error                  { return nil }
func (u userRepo) AssignRole(context.Context, uuid.UUID, uuid.UUID) error    { return nil }
func (u userRepo) ReplaceRole(context.Context, uuid.UUID, uuid.UUID) error   { return nil }
func (u userRepo) AddMembership(context.Context, uuid.UUID, uuid.UUID) error { return nil }
func (u userRepo) GetByID(context.Context, uuid.UUID, uuid.UUID) (users.User, error) {
	return u.user, nil
}
func (u userRepo) GetByUsername(_ context.Context, username string) (users.User, error) {
	if username != u.user.Username {
		return users.User{}, users.ErrUserNotFound
	}
	return u.user, nil
}
func (u userRepo) GetByLogin(_ context.Context, login string) (users.User, error) {
	if login != u.user.Username && login != u.user.Email {
		return users.User{}, users.ErrUserNotFound
	}
	return u.user, nil
}
func (u userRepo) GetByIDGlobal(context.Context, uuid.UUID) (users.User, error) { return u.user, nil }
func (u userRepo) List(context.Context, uuid.UUID, pagination.Params) ([]users.User, int, error) {
	return []users.User{u.user}, 1, nil
}
func (u userRepo) Update(context.Context, users.User) error         { return nil }
func (u userRepo) UpdatePassword(context.Context, users.User) error { return nil }

type roleRepo struct{}

func (roleRepo) ListRoles(context.Context) ([]roles.Role, error) { return nil, nil }
func (roleRepo) ListPermissions(context.Context) ([]roles.Permission, error) {
	return nil, nil
}
func (roleRepo) PermissionsForRole(_ context.Context, roleName string) ([]string, error) {
	if roleName == constants.RoleAdmin {
		return []string{constants.PermissionUsersManage, constants.PermissionFarmsRead, constants.PermissionAuditRead}, nil
	}
	return []string{constants.PermissionFarmsRead}, nil
}
func (roleRepo) RoleByName(_ context.Context, name string) (roles.Role, error) {
	return roles.Role{ID: uuid.New(), Name: name}, nil
}
func (roleRepo) RoleByUserID(context.Context, uuid.UUID) (roles.Role, error) {
	return roles.Role{Name: constants.RoleAdmin}, nil
}

type auditRepo struct{}

func (auditRepo) Insert(context.Context, audit.Entry) error { return nil }
func (auditRepo) List(context.Context, uuid.UUID, pagination.Params) ([]audit.Entry, int, error) {
	return nil, 0, nil
}

func newAuthService(t *testing.T, user users.User, refresh *memRefreshRepo) *Service {
	t.Helper()
	userService := users.NewService(userRepo{user: user}, roles.NewService(roleRepo{}), audit.NewService(auditRepo{}), testhelpers.ImmediateTx{})
	return NewService(refresh, userService, testhelpers.TokenManager(t), audit.NewService(auditRepo{}), testhelpers.ImmediateTx{}, 15*time.Minute, 24*time.Hour)
}

func activeAdmin(t *testing.T) users.User {
	t.Helper()
	admin := principals.Admin()
	return users.User{
		ID: admin.UserID, FarmID: admin.FarmID, Username: "admin", Email: "admin@sri-renuka.local",
		PasswordHash: testhelpers.MustHash(t, "Admin123!"),
		DisplayName:  "Farm Admin", Status: constants.StatusActive, Role: constants.RoleAdmin,
		CreatedAt: time.Now().UTC(), Version: 1,
	}
}
