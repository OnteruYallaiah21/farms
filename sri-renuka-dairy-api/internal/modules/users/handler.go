package users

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

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	users, meta, err := h.service.List(r.Context(), principal.FarmID, pagination.FromRequest(r))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	data := make([]UserResponse, 0, len(users))
	for _, user := range users {
		data = append(data, ToResponse(user))
	}
	response.Paginated(w, r, data, meta)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	userID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "User id is invalid", nil)
		return
	}
	user, err := h.service.Get(r.Context(), principal, userID)
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, "User retrieved", ToResponse(user))
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	var req CreateUserRequest
	if err := validation.DecodeJSON(w, r, &req, h.maxBodyBytes); err != nil {
		response.Fail(w, r, err)
		return
	}
	if err := validation.Struct(req); err != nil {
		response.Fail(w, r, err)
		return
	}
	idempotency.Write(w, r, h.idempotency, principal, req, http.StatusCreated, "User created successfully", func(ctx context.Context) (any, error) {
		user, err := h.service.Create(ctx, principal, req, response.RequestID(r))
		if err != nil {
			return nil, err
		}
		return ToResponse(user), nil
	})
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	userID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "User id is invalid", nil)
		return
	}
	var req UpdateUserRequest
	if err := validation.DecodeJSON(w, r, &req, h.maxBodyBytes); err != nil {
		response.Fail(w, r, err)
		return
	}
	if err := validation.Struct(req); err != nil {
		response.Fail(w, r, err)
		return
	}
	idempotency.Write(w, r, h.idempotency, principal, req, http.StatusOK, "User updated successfully", func(ctx context.Context) (any, error) {
		user, err := h.service.Update(ctx, principal, userID, req, response.RequestID(r))
		if err != nil {
			return nil, err
		}
		return ToResponse(user), nil
	})
}
