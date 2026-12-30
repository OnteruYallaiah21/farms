package herdreports

import (
	"github.com/go-chi/chi/v5"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
)

func RegisterRoutes(r chi.Router, handler *Handler) {
	r.With(middleware.RequirePermission(constants.PermissionHerdReportsRead)).Get("/herd-reports", handler.List)
	r.With(middleware.RequirePermission(constants.PermissionHerdReportsCreate)).Post("/herd-reports", handler.Create)
	r.With(middleware.RequirePermission(constants.PermissionHerdReportsRead)).Get("/herd-reports/{id}/image", handler.Image)
}
