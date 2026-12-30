package finance

import (
	"github.com/go-chi/chi/v5"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
)

func RegisterRoutes(r chi.Router, handler *Handler) {
	r.With(middleware.RequirePermission(constants.PermissionFinancialRead)).Get("/financial-entries", handler.List)
	r.With(middleware.RequirePermission(constants.PermissionFinancialRead)).Post("/financial-entries", handler.Create)
}
