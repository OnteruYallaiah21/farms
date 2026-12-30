package idempmem

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/modules/idempotency"
	"sri-renuka-dairy-api/tests/testhelpers"
)

type Repo struct {
	mu      sync.Mutex
	records map[string]idempotency.Record
}

func NewRepo() *Repo {
	return &Repo{records: map[string]idempotency.Record{}}
}

func (r *Repo) key(farmID, actorID uuid.UUID, requestKey string) string {
	return farmID.String() + ":" + actorID.String() + ":" + requestKey
}

func (r *Repo) Reserve(_ context.Context, record idempotency.Record) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := r.key(record.FarmID, record.ActorID, record.RequestKey)
	if _, exists := r.records[key]; exists {
		return false, nil
	}
	r.records[key] = record
	return true, nil
}

func (r *Repo) GetForUpdate(_ context.Context, farmID, actorID uuid.UUID, requestKey string) (idempotency.Record, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	record, ok := r.records[r.key(farmID, actorID, requestKey)]
	if !ok {
		return idempotency.Record{}, fmt.Errorf("request key not found after conflict")
	}
	return record, nil
}

func (r *Repo) Complete(_ context.Context, id uuid.UUID, status int, message string, data []byte, completedAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for key, record := range r.records {
		if record.ID != id {
			continue
		}
		record.ResponseStatus = &status
		record.ResponseMessage = &message
		record.ResponseData = data
		record.CompletedAt = &completedAt
		r.records[key] = record
		return nil
	}
	return fmt.Errorf("request key not found")
}

func Service() *idempotency.Service {
	return idempotency.NewService(NewRepo(), testhelpers.ImmediateTx{})
}
