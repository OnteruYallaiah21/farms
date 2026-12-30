package herdreports

import (
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/modules/idempotency"
	"sri-renuka-dairy-api/internal/platform/storage"
	"sri-renuka-dairy-api/internal/shared/actors"
)

type Module struct {
	Service *Service
	Handler *Handler
}

func NewModule(pool *pgxpool.Pool, auditService *audit.Service, tx TransactionRunner, idempotencyService *idempotency.Service, store storage.Store, maxUploadBytes int64) *Module {
	repository := NewPostgresRepository(pool)
	service := NewService(repository, auditService, tx, store, maxUploadBytes, actors.NewDirectory(pool))
	return &Module{
		Service: service,
		Handler: NewHandler(service, idempotencyService, maxUploadBytes),
	}
}

func OpenLocalStore(path string) storage.Store {
	store, err := storage.NewLocalStore(path)
	if err != nil {
		slog.Error("open local storage", "error", err)
		return unavailableStore{}
	}
	return store
}
