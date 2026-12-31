package health

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/modules/idempotency"
	"sri-renuka-dairy-api/internal/shared/pagination"
	"sri-renuka-dairy-api/internal/shared/response"
	"sri-renuka-dairy-api/internal/shared/validation"
)

type Handler struct {
	service      *Service
	idempotency  *idempotency.Service
	maxBodyBytes int64
}

func NewHandler(service *Service, idempotencyService *idempotency.Service, maxBodyBytes int64) *Handler {
	return &Handler{service: service, idempotency: idempotencyService, maxBodyBytes: maxBodyBytes}
}

func (h *Handler) ListHolds(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	items, meta, err := h.service.ListHolds(r.Context(), principal, r.URL.Query().Get("animal_id"), r.URL.Query().Get("status"), pagination.FromRequest(r))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	data := make([]HoldResponse, 0, len(items))
	for _, item := range items {
		data = append(data, ToHoldResponse(item))
	}
	response.Paginated(w, r, data, meta)
}

func (h *Handler) CreateHold(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	var req CreateHoldRequest
	if err := validation.DecodeJSON(w, r, &req, h.maxBodyBytes); err != nil {
		response.Fail(w, r, err)
		return
	}
	if err := validation.Struct(req); err != nil {
		response.Fail(w, r, err)
		return
	}
	idempotency.Write(w, r, h.idempotency, principal, req, http.StatusCreated, "Health hold raised", func(ctx context.Context) (any, error) {
		item, err := h.service.CreateHold(ctx, principal, req, response.RequestID(r))
		if err != nil {
			return nil, err
		}
		return ToHoldResponse(item), nil
	})
}

func (h *Handler) ReleaseHold(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	holdID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "Invalid hold id", nil)
		return
	}
	var req ReleaseHoldRequest
	if err := validation.DecodeJSON(w, r, &req, h.maxBodyBytes); err != nil {
		response.Fail(w, r, err)
		return
	}
	if err := validation.Struct(req); err != nil {
		response.Fail(w, r, err)
		return
	}
	item, err := h.service.ReleaseHold(r.Context(), principal, holdID, req, response.RequestID(r))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, "Health hold released", ToHoldResponse(item))
}

func (h *Handler) ListTreatments(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	items, meta, err := h.service.ListTreatments(r.Context(), principal, r.URL.Query().Get("animal_id"), pagination.FromRequest(r))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	data := make([]TreatmentResponse, 0, len(items))
	for _, item := range items {
		data = append(data, ToTreatmentResponse(item))
	}
	response.Paginated(w, r, data, meta)
}

func (h *Handler) CreateTreatment(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	var req CreateTreatmentRequest
	if err := validation.DecodeJSON(w, r, &req, h.maxBodyBytes); err != nil {
		response.Fail(w, r, err)
		return
	}
	if err := validation.Struct(req); err != nil {
		response.Fail(w, r, err)
		return
	}
	idempotency.Write(w, r, h.idempotency, principal, req, http.StatusCreated, "Treatment recorded", func(ctx context.Context) (any, error) {
		item, err := h.service.CreateTreatment(ctx, principal, req, response.RequestID(r))
		if err != nil {
			return nil, err
		}
		return ToTreatmentResponse(item), nil
	})
}
