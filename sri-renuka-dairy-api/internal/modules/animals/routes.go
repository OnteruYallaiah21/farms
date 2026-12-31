package animals

import (
	"github.com/go-chi/chi/v5"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
)

func RegisterRoutes(r chi.Router, handler *Handler) {
	r.With(middleware.RequirePermission(constants.PermissionAnimalsRead)).Get("/sheds", handler.ListSheds)
	r.With(middleware.RequirePermission(constants.PermissionAnimalsRead)).Get("/animals", handler.List)
	r.With(middleware.RequirePermission(constants.PermissionAnimalsCreate)).Post("/animals", handler.Register)
	r.With(middleware.RequirePermission(constants.PermissionAnimalsRead)).Get("/animals/{id}", handler.Get)
	r.With(middleware.RequirePermission(constants.PermissionAnimalsUpdate)).Patch("/animals/{id}", handler.Update)
	r.With(middleware.RequirePermission(constants.PermissionAnimalsRead)).Get("/animals/{id}/history", handler.History)
	r.With(middleware.RequirePermission(constants.PermissionAnimalsUpdate)).Post("/animals/{id}/status", handler.UpdateStatus)
	r.With(middleware.RequirePermission(constants.PermissionPurchaseRead)).Get("/animals/{id}/purchase", handler.GetPurchase)
	r.With(middleware.RequirePermission(constants.PermissionPurchaseWrite)).Post("/animals/{id}/purchase/attachments", handler.UploadPurchaseAttachment)
	r.With(middleware.RequirePermission(constants.PermissionPurchaseRead)).Get("/animals/{id}/purchase/attachments/{file_id}", handler.DownloadPurchaseAttachment)
	r.With(middleware.RequirePermission(constants.PermissionAnimalsRead)).Get("/animal-change-requests", handler.ListChangeRequests)
	r.With(middleware.RequirePermission(constants.PermissionAnimalsRead)).Post("/animal-change-requests", handler.CreateChangeRequest)
	r.With(middleware.RequirePermission(constants.PermissionAnimalsRead)).Get("/animal-change-requests/{id}", handler.GetChangeRequest)
	r.With(middleware.RequirePermission(constants.PermissionAnimalsUpdate)).Post("/animal-change-requests/{id}/decisions", handler.DecideChangeRequest)
}
