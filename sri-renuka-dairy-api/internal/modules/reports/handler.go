package reports

import (
	"net/http"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
	"sri-renuka-dairy-api/internal/shared/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Overview(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	if principal.Role != constants.RoleAdmin && principal.Role != constants.RoleOperator {
		response.Error(w, r, http.StatusForbidden, "PERMISSION_DENIED", "Permission denied", nil)
		return
	}
	overview, err := h.service.Overview(r.Context(), principal)
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, "Overview retrieved", overview)
}

func (h *Handler) Analytics(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	if principal.Role != constants.RoleAdmin && principal.Role != constants.RoleOperator {
		response.Error(w, r, http.StatusForbidden, "PERMISSION_DENIED", "Permission denied", nil)
		return
	}
	query, err := parseAnalyticsQuery(r)
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_QUERY", err.Error(), nil)
		return
	}
	var data Analytics
	if query.Custom {
		data, err = h.service.AnalyticsBetween(r.Context(), principal, query.From, query.To)
	} else {
		data, err = h.service.Analytics(r.Context(), principal, query.MonthsBack)
	}
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, "Analytics retrieved", data)
}

func (h *Handler) MilkYield(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	data, err := h.service.MilkYield(r.Context(), principal, r.URL.Query().Get("period"), r.URL.Query().Get("date"))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, "Milk yield retrieved", data)
}

func (h *Handler) ChartVisuals(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	query, err := parseAnalyticsQuery(r)
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_QUERY", err.Error(), nil)
		return
	}
	data, err := h.service.ChartVisuals(r.Context(), principal, query)
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, "Chart visuals retrieved", data)
}

func (h *Handler) FeedYield(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	data, err := h.service.FeedYield(r.Context(), principal, r.URL.Query().Get("period"), r.URL.Query().Get("date"))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, "Feed yield retrieved", data)
}

func (h *Handler) MilkYieldVisual(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	data, err := h.service.MilkYieldVisual(r.Context(), principal, r.URL.Query().Get("period"), r.URL.Query().Get("date"))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, "Milk yield chart retrieved", data)
}
