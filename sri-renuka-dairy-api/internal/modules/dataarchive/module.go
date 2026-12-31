package dataarchive

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/config"
	"sri-renuka-dairy-api/internal/modules/audit"
)

type Module struct {
	Service *Service
	Handler *Handler
}

func NewModule(pool *pgxpool.Pool, db config.DatabaseConfig, auditService *audit.Service) *Module {
	service := NewService(pool, db, auditService)
	return &Module{
		Service: service,
		Handler: NewHandler(service),
	}
}
