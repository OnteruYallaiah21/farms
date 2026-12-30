package farms

import (
	"github.com/go-chi/chi/v5"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
)

func RegisterRoutes(r chi.Router, handler *Handler) {
	r.With(middleware.RequirePermission(constants.PermissionFarmsRead)).Get("/farms", handler.List)
	r.With(middleware.RequirePermission(constants.PermissionFarmsRead)).Get("/farms/{id}", handler.Get)
	r.With(middleware.RequirePermission(constants.PermissionFarmsManage)).Post("/farms", handler.Create)
	r.With(middleware.RequirePermission(constants.PermissionFarmsManage)).Patch("/farms/{id}", handler.Update)
}
