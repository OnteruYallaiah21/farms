package milksales

import (
	"github.com/go-chi/chi/v5"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
)

func RegisterRoutes(r chi.Router, handler *Handler) {
	r.With(middleware.RequirePermission(constants.PermissionSalesRead)).Get("/milk-customers", handler.ListCustomers)
	r.With(middleware.RequirePermission(constants.PermissionSalesCreate)).Post("/milk-customers", handler.CreateCustomer)
	r.With(middleware.RequirePermission(constants.PermissionSalesRead)).Get("/milk-sales", handler.ListSales)
	r.With(middleware.RequirePermission(constants.PermissionSalesCreate)).Post("/milk-sales", handler.CreateSale)
	r.With(middleware.RequirePermission(constants.PermissionSalesCreate)).Patch("/milk-sales/{id}", handler.UpdateSale)
}
