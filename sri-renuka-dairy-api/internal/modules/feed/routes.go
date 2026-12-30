package feed

import (
	"github.com/go-chi/chi/v5"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
)

func RegisterRoutes(r chi.Router, handler *Handler) {
	r.With(middleware.RequirePermission(constants.PermissionFeedRead)).Get("/feed-entries", handler.List)
	r.With(middleware.RequirePermission(constants.PermissionFeedCreate)).Post("/feed-entries", handler.Create)
}
