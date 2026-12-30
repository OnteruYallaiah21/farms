package audit

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/pagination"
)

type memRepo struct {
	entries []Entry
}

func (m *memRepo) Insert(_ context.Context, entry Entry) error {
	m.entries = append(m.entries, entry)
	return nil
}

func (m *memRepo) List(_ context.Context, farmID uuid.UUID, params pagination.Params) ([]Entry, int, error) {
	filtered := make([]Entry, 0)
	for _, entry := range m.entries {
		if entry.FarmID != nil && *entry.FarmID == farmID {
			filtered = append(filtered, entry)
		}
	}
	return filtered, len(filtered), nil
}

func TestRecord_Success(t *testing.T) {
	repo := &memRepo{}
	service := NewService(repo)
	farmID := uuid.New()
	userID := uuid.New()
	if err := service.Record(context.Background(), RecordInput{
		FarmID:       &farmID,
		UserID:       &userID,
		Module:       "auth",
		Action:       "login",
		ResourceType: "session",
		RequestID:    "req-1",
	}); err != nil {
		t.Fatal(err)
	}
	if len(repo.entries) != 1 {
		t.Fatalf("entries = %d", len(repo.entries))
	}
}

func TestList_FarmScoped(t *testing.T) {
	farmA := uuid.New()
	farmB := uuid.New()
	repo := &memRepo{entries: []Entry{
		{ID: uuid.New(), FarmID: &farmA, Module: "auth", Action: "login", ResourceType: "session"},
		{ID: uuid.New(), FarmID: &farmB, Module: "auth", Action: "login", ResourceType: "session"},
	}}
	service := NewService(repo)
	entries, meta, err := service.List(context.Background(), farmA, pagination.Params{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || meta.TotalRecords != 1 {
		t.Fatalf("got %d records", len(entries))
	}
}
