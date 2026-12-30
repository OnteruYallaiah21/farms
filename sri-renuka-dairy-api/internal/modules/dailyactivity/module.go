package dailyactivity

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/modules/idempotency"
	"sri-renuka-dairy-api/internal/shared/actors"
)

type Module struct {
	Service *Service
	Handler *Handler
}

func NewModule(pool *pgxpool.Pool, auditService *audit.Service, tx TransactionRunner, idempotencyService *idempotency.Service, maxBodyBytes int64) *Module {
	repository := NewPostgresRepository(pool)
	service := NewService(repository, auditService, tx, actors.NewDirectory(pool))
	return &Module{
		Service: service,
		Handler: NewHandler(service, idempotencyService, maxBodyBytes),
	}
}
