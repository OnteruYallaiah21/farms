package health

import (
	"github.com/go-chi/chi/v5"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
)

func RegisterRoutes(r chi.Router, handler *Handler) {
	r.With(middleware.RequirePermission(constants.PermissionHealthRead)).Get("/health-holds", handler.ListHolds)
	r.With(middleware.RequirePermission(constants.PermissionHealthCreate)).Post("/health-holds", handler.CreateHold)
	r.With(middleware.RequirePermission(constants.PermissionHealthRelease)).Post("/health-holds/{id}/release", handler.ReleaseHold)
	r.With(middleware.RequirePermission(constants.PermissionTreatmentsRead)).Get("/treatments", handler.ListTreatments)
	r.With(middleware.RequirePermission(constants.PermissionTreatmentsCreate)).Post("/treatments", handler.CreateTreatment)
}
