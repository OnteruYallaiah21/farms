package reports

import (
	"github.com/go-chi/chi/v5"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
)

func RegisterRoutes(r chi.Router, handler *Handler) {
	r.With(middleware.RequirePermission(constants.PermissionReportsRead)).Get("/reports/overview", handler.Overview)
	r.With(middleware.RequirePermission(constants.PermissionReportsRead)).Get("/reports/analytics", handler.Analytics)
	r.With(middleware.RequirePermission(constants.PermissionMilkRead)).Get("/reports/milk-yield", handler.MilkYield)
	r.With(middleware.RequirePermission(constants.PermissionFeedRead)).Get("/reports/feed-yield", handler.FeedYield)
	r.With(middleware.RequirePermission(constants.PermissionReportsRead)).Get("/reports/chart-visuals", handler.ChartVisuals)
	r.With(middleware.RequirePermission(constants.PermissionMilkRead)).Get("/reports/milk-yield-visual", handler.MilkYieldVisual)
}
