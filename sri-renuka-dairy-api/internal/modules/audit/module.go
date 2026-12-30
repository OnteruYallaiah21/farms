package audit

import "github.com/jackc/pgx/v5/pgxpool"

type Module struct {
	Service *Service
	Handler *Handler
}

func NewModule(pool *pgxpool.Pool) *Module {
	repository := NewPostgresRepository(pool)
	service := NewService(repository)
	return &Module{
		Service: service,
		Handler: NewHandler(service),
	}
}
