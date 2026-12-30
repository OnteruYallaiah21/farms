package users

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/modules/idempotency"
	"sri-renuka-dairy-api/internal/modules/roles"
)

type Module struct {
	Repository *PostgresRepository
	Service    *Service
	Handler    *Handler
}

func NewModule(pool *pgxpool.Pool, roleService *roles.Service, auditService *audit.Service, tx TransactionRunner, idempotencyService *idempotency.Service, maxBodyBytes int64) *Module {
	repository := NewPostgresRepository(pool)
	service := NewService(repository, roleService, auditService, tx)
	return &Module{
		Repository: repository,
		Service:    service,
		Handler:    NewHandler(service, idempotencyService, maxBodyBytes),
	}
}
