package farms

import (
	"context"
	"sync"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/shared/pagination"
	"sri-renuka-dairy-api/tests/testhelpers"
)

type memFarmRepo struct {
	mu          sync.Mutex
	farms       map[uuid.UUID]Farm
	memberships map[uuid.UUID]map[uuid.UUID]struct{}
}

func newMemFarmRepo() *memFarmRepo {
	return &memFarmRepo{
		farms:       make(map[uuid.UUID]Farm),
		memberships: make(map[uuid.UUID]map[uuid.UUID]struct{}),
	}
}

func (m *memFarmRepo) Create(_ context.Context, farm Farm) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, existing := range m.farms {
		if existing.Code == farm.Code {
			return ErrFarmAlreadyExists
		}
	}
	m.farms[farm.ID] = farm
	return nil
}

func (m *memFarmRepo) GetByID(_ context.Context, farmID uuid.UUID) (Farm, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	farm, ok := m.farms[farmID]
	if !ok {
		return Farm{}, ErrFarmNotFound
	}
	return farm, nil
}

func (m *memFarmRepo) GetByCode(_ context.Context, code string) (Farm, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, farm := range m.farms {
		if farm.Code == code {
			return farm, nil
		}
	}
	return Farm{}, ErrFarmNotFound
}

func (m *memFarmRepo) ListForUser(_ context.Context, userID uuid.UUID, params pagination.Params) ([]Farm, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	result := make([]Farm, 0)
	for farmID := range m.memberships[userID] {
		result = append(result, m.farms[farmID])
	}
	return result, len(result), nil
}

func (m *memFarmRepo) Update(_ context.Context, farm Farm) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	current, ok := m.farms[farm.ID]
	if !ok || current.Version != farm.Version {
		return ErrStaleFarmVersion
	}
	farm.Version++
	m.farms[farm.ID] = farm
	return nil
}

func (m *memFarmRepo) IsMember(_ context.Context, userID, farmID uuid.UUID) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.memberships[userID][farmID]
	return ok, nil
}

func (m *memFarmRepo) AddMembership(_ context.Context, userID, farmID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.memberships[userID] == nil {
		m.memberships[userID] = make(map[uuid.UUID]struct{})
	}
	m.memberships[userID][farmID] = struct{}{}
	return nil
}

type memAuditRepo struct{}

func (memAuditRepo) Insert(context.Context, audit.Entry) error { return nil }
func (memAuditRepo) List(context.Context, uuid.UUID, pagination.Params) ([]audit.Entry, int, error) {
	return nil, 0, nil
}

func newFarmService(repo *memFarmRepo) *Service {
	return NewService(repo, repo, audit.NewService(memAuditRepo{}), testhelpers.ImmediateTx{})
}
