package users

import (
	"context"
	"strings"
	"sync"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/modules/roles"
	"sri-renuka-dairy-api/internal/shared/pagination"
	"sri-renuka-dairy-api/tests/testhelpers"
)

type memUserRepo struct {
	mu    sync.Mutex
	users map[uuid.UUID]User
}

func newMemUserRepo() *memUserRepo {
	return &memUserRepo{users: make(map[uuid.UUID]User)}
}

func (m *memUserRepo) Create(_ context.Context, user User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, existing := range m.users {
		if existing.Username == user.Username {
			return ErrUsernameTaken
		}
		if strings.EqualFold(existing.Email, user.Email) {
			return ErrEmailTaken
		}
	}
	m.users[user.ID] = user
	return nil
}
func (m *memUserRepo) AssignRole(context.Context, uuid.UUID, uuid.UUID) error   { return nil }
func (m *memUserRepo) ReplaceRole(_ context.Context, userID, _ uuid.UUID) error { return nil }
func (m *memUserRepo) AddMembership(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}
func (m *memUserRepo) GetByID(_ context.Context, farmID, userID uuid.UUID) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	user, ok := m.users[userID]
	if !ok || user.FarmID != farmID {
		return User{}, ErrUserNotFound
	}
	return user, nil
}
func (m *memUserRepo) GetByUsername(_ context.Context, username string) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, user := range m.users {
		if user.Username == username {
			return user, nil
		}
	}
	return User{}, ErrUserNotFound
}
func (m *memUserRepo) GetByLogin(_ context.Context, login string) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	lower := strings.ToLower(strings.TrimSpace(login))
	for _, user := range m.users {
		if user.Username == lower || strings.EqualFold(user.Email, lower) {
			return user, nil
		}
	}
	return User{}, ErrUserNotFound
}
func (m *memUserRepo) GetByIDGlobal(_ context.Context, userID uuid.UUID) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	user, ok := m.users[userID]
	if !ok {
		return User{}, ErrUserNotFound
	}
	return user, nil
}
func (m *memUserRepo) List(_ context.Context, farmID uuid.UUID, _ pagination.Params) ([]User, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	result := make([]User, 0)
	for _, user := range m.users {
		if user.FarmID == farmID {
			result = append(result, user)
		}
	}
	return result, len(result), nil
}
func (m *memUserRepo) Update(_ context.Context, user User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	current, ok := m.users[user.ID]
	if !ok || current.Version != user.Version {
		return ErrStaleUserVersion
	}
	user.Version++
	m.users[user.ID] = user
	return nil
}
func (m *memUserRepo) UpdatePassword(_ context.Context, user User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	current, ok := m.users[user.ID]
	if !ok || current.Version != user.Version {
		return ErrStaleUserVersion
	}
	user.Version++
	m.users[user.ID] = user
	return nil
}

type roleRepo struct{}

func (roleRepo) ListRoles(context.Context) ([]roles.Role, error) { return nil, nil }
func (roleRepo) ListPermissions(context.Context) ([]roles.Permission, error) {
	return nil, nil
}
func (roleRepo) PermissionsForRole(_ context.Context, roleName string) ([]string, error) {
	if roleName == "ADMIN" {
		return []string{"users.manage", "users.read", "farms.read"}, nil
	}
	return []string{"farms.read"}, nil
}
func (roleRepo) RoleByName(_ context.Context, name string) (roles.Role, error) {
	return roles.Role{ID: uuid.New(), Name: name}, nil
}
func (roleRepo) RoleByUserID(context.Context, uuid.UUID) (roles.Role, error) {
	return roles.Role{Name: "WORKER"}, nil
}

type auditRepo struct{}

func (auditRepo) Insert(context.Context, audit.Entry) error { return nil }
func (auditRepo) List(context.Context, uuid.UUID, pagination.Params) ([]audit.Entry, int, error) {
	return nil, 0, nil
}

func newUserService(repo *memUserRepo) *Service {
	return NewService(repo, roles.NewService(roleRepo{}), audit.NewService(auditRepo{}), testhelpers.ImmediateTx{})
}
