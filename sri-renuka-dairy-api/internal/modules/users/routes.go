package users

import (
	"github.com/go-chi/chi/v5"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
)

func RegisterRoutes(r chi.Router, handler *Handler) {
	r.With(middleware.RequirePermission(constants.PermissionUsersManage)).Get("/users", handler.List)
	r.Get("/users/{id}", handler.Get)
	r.With(middleware.RequirePermission(constants.PermissionUsersManage)).Post("/users", handler.Create)
	r.With(middleware.RequirePermission(constants.PermissionUsersManage)).Patch("/users/{id}", handler.Update)
}
