package audit

import (
	"net/http"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/pagination"
	"sri-renuka-dairy-api/internal/shared/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		response.Error(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "Authentication required", nil)
		return
	}
	params := pagination.FromRequest(r)
	entries, meta, err := h.service.List(r.Context(), principal.FarmID, params)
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
