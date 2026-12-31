package milksales

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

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

func (h *Handler) ListCustomers(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	customers, meta, err := h.service.ListCustomers(r.Context(), principal, pagination.FromRequest(r))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	data := make([]CustomerResponse, 0, len(customers))
	for _, customer := range customers {
		data = append(data, ToCustomerResponse(customer))
	}
	response.Paginated(w, r, data, meta)
}

func (h *Handler) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	var req CreateCustomerRequest
	if err := validation.DecodeJSON(w, r, &req, h.maxBodyBytes); err != nil {
		response.Fail(w, r, err)
		return
	}
	if err := validation.Struct(req); err != nil {
		response.Fail(w, r, err)
		return
	}
	idempotency.Write(w, r, h.idempotency, principal, req, http.StatusCreated, "Customer saved", func(ctx context.Context) (any, error) {
		customer, err := h.service.CreateCustomer(ctx, principal, req, response.RequestID(r))
		if err != nil {
			return nil, err
		}
		return ToCustomerResponse(customer), nil
	})
}

func (h *Handler) ListSales(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	sales, meta, err := h.service.ListSales(r.Context(), principal, r.URL.Query().Get("farm_date"), r.URL.Query().Get("customer_id"), pagination.FromRequest(r))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	data := make([]SaleResponse, 0, len(sales))
	for _, sale := range sales {
		data = append(data, ToSaleResponse(sale))
	}
	response.Paginated(w, r, data, meta)
}

func (h *Handler) CreateSale(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	var req CreateSaleRequest
	if err := validation.DecodeJSON(w, r, &req, h.maxBodyBytes); err != nil {
		response.Fail(w, r, err)
		return
	}
	if err := validation.Struct(req); err != nil {
		response.Fail(w, r, err)
		return
	}
	idempotency.Write(w, r, h.idempotency, principal, req, http.StatusCreated, "Milk sale recorded", func(ctx context.Context) (any, error) {
		sale, err := h.service.CreateSale(ctx, principal, req, response.RequestID(r))
		if err != nil {
			return nil, err
		}
		return ToSaleResponse(sale), nil
	})
}

func (h *Handler) UpdateSale(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	var req UpdateSaleRequest
	if err := validation.DecodeJSON(w, r, &req, h.maxBodyBytes); err != nil {
		response.Fail(w, r, err)
		return
	}
	if err := validation.Struct(req); err != nil {
		response.Fail(w, r, err)
		return
	}
	sale, err := h.service.UpdateSale(r.Context(), principal, chi.URLParam(r, "id"), req, response.RequestID(r))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, "Milk sale updated", ToSaleResponse(sale))
}
