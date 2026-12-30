package roles

import (
	"github.com/go-chi/chi/v5"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
)

func RegisterRoutes(r chi.Router, handler *Handler) {
	r.With(middleware.RequirePermission(constants.PermissionUsersManage)).Get("/roles", handler.ListRoles)
	r.With(middleware.RequirePermission(constants.PermissionUsersManage)).Get("/permissions", handler.ListPermissions)
}
