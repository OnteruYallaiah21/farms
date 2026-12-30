package farms

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/modules/idempotency"
)

type Module struct {
	Service *Service
	Handler *Handler
}

func NewModule(pool *pgxpool.Pool, membership MembershipWriter, auditService *audit.Service, tx TransactionRunner, idempotencyService *idempotency.Service, maxBodyBytes int64) *Module {
	repository := NewPostgresRepository(pool)
	service := NewService(repository, membership, auditService, tx)
	return &Module{
		Service: service,
		Handler: NewHandler(service, idempotencyService, maxBodyBytes),
	}
}
