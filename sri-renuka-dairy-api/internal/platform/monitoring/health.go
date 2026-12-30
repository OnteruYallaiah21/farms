package monitoring

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/shared/response"
)

type Health struct {
	pool *pgxpool.Pool
}

func NewHealth(pool *pgxpool.Pool) *Health {
	return &Health{pool: pool}
}

func (h *Health) Live(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, r, http.StatusOK, "alive", map[string]string{"status": "ok"})
}

func (h *Health) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := h.pool.Ping(ctx); err != nil {
		response.Error(w, r, http.StatusServiceUnavailable, "NOT_READY", "Application is not ready", nil)
		return
	}
	response.JSON(w, r, http.StatusOK, "ready", map[string]string{"status": "ok"})
}
