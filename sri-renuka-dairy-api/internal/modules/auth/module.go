package auth

import (
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/modules/users"
	"sri-renuka-dairy-api/internal/platform/security"
)

type Module struct {
	Service *Service
	Handler *Handler
}

func NewModule(pool *pgxpool.Pool, userService *users.Service, tokens *security.TokenManager, auditService *audit.Service, tx TransactionRunner, accessTTL, refreshTTL time.Duration, maxBodyBytes int64) *Module {
	repository := NewPostgresRepository(pool)
	service := NewService(repository, userService, tokens, auditService, tx, accessTTL, refreshTTL)
	return &Module{
		Service: service,
		Handler: NewHandler(service, maxBodyBytes),
	}
}
