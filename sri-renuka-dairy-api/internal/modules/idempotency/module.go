package idempotency

import "github.com/jackc/pgx/v5/pgxpool"

type Module struct {
	Service *Service
}

func NewModule(pool *pgxpool.Pool, tx TransactionRunner) *Module {
	return &Module{Service: NewService(NewPostgresRepository(pool), tx)}
}
