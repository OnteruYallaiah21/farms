package milk

import (
	"context"
	"net/http"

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

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	entries, meta, err := h.service.List(r.Context(), principal, r.URL.Query().Get("animal_id"), r.URL.Query().Get("farm_date"), pagination.FromRequest(r))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	data := make([]EntryResponse, 0, len(entries))
	for _, entry := range entries {
		data = append(data, ToResponse(entry))
	}
	response.Paginated(w, r, data, meta)
}

func (h *Handler) Start(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	var req StartEntryRequest
	if err := validation.DecodeJSON(w, r, &req, h.maxBodyBytes); err != nil {
		response.Fail(w, r, err)
		return
	}
	if err := validation.Struct(req); err != nil {
		response.Fail(w, r, err)
		return
	}
	idempotency.Write(w, r, h.idempotency, principal, req, http.StatusCreated, "Milking started", func(ctx context.Context) (any, error) {
		entry, err := h.service.Start(ctx, principal, req, response.RequestID(r))
		if err != nil {
			return nil, err
		}
		return ToResponse(entry), nil
	})
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	var req CreateEntryRequest
	if err := validation.DecodeJSON(w, r, &req, h.maxBodyBytes); err != nil {
		response.Fail(w, r, err)
		return
	}
	if err := validation.Struct(req); err != nil {
		response.Fail(w, r, err)
		return
	}
	idempotency.Write(w, r, h.idempotency, principal, req, http.StatusCreated, "Milk entry submitted", func(ctx context.Context) (any, error) {
		entry, err := h.service.Create(ctx, principal, req, response.RequestID(r))
		if err != nil {
			return nil, err
		}
		return ToResponse(entry), nil
	})
}
