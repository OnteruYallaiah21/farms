package bills

import (
	"github.com/go-chi/chi/v5"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
)

func RegisterRoutes(r chi.Router, handler *Handler) {
	r.With(middleware.RequireAnyPermission(constants.PermissionExpensesCreate, constants.PermissionExpensesApprove)).Get("/bills", handler.List)
	r.With(middleware.RequirePermission(constants.PermissionExpensesCreate)).Post("/bills", handler.Create)
	r.With(middleware.RequirePermission(constants.PermissionExpensesCreate)).Patch("/bills/{id}", handler.Update)
	r.With(middleware.RequireAnyPermission(constants.PermissionExpensesCreate, constants.PermissionExpensesApprove)).Get("/bills/{id}", handler.Get)
	r.With(middleware.RequirePermission(constants.PermissionExpensesApprove)).Post("/bills/{id}/decisions", handler.Decide)
	r.With(middleware.RequirePermission(constants.PermissionExpensesCreate)).Post("/bills/{id}/attachments", handler.UploadAttachment)
	r.With(middleware.RequireAnyPermission(constants.PermissionExpensesCreate, constants.PermissionExpensesApprove)).Get("/bills/{id}/attachments/{file_id}", handler.DownloadAttachment)
	r.With(middleware.RequirePermission(constants.PermissionExpensesSubmit)).Post("/bills/{id}/submit", handler.Submit)
}
