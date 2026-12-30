package dailyactivity

import (
	"github.com/go-chi/chi/v5"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
)

func RegisterRoutes(r chi.Router, handler *Handler) {
	r.With(middleware.RequirePermission(constants.PermissionMilkRead)).Get("/daily-activities", handler.List)
	r.With(middleware.RequirePermission(constants.PermissionMilkCreate)).Post("/daily-activities", handler.Create)
}
