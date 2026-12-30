package reports

import "github.com/jackc/pgx/v5/pgxpool"

type Module struct {
	Service *Service
	Handler *Handler
}

func NewModule(pool *pgxpool.Pool) *Module {
	service := NewService(pool)
	return &Module{
		Service: service,
		Handler: NewHandler(service),
	}
}
