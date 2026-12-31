package dataarchive

import (
	"errors"
	"io"
	"net/http"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Download(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		response.Error(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "Authentication required", nil)
		return
	}

	result, err := h.service.BuildArchive(r.Context(), principal, response.RequestID(r))
	if err != nil {
		if errors.Is(err, ErrArchiveUnavailable) {
			response.Error(w, r, http.StatusServiceUnavailable, "ARCHIVE_UNAVAILABLE",
				"Database archive is not available on this server. Use make archive-snapshot locally or rebuild the API image with PostgreSQL client tools.", nil)
			return
		}
		response.Fail(w, r, err)
		return
	}
	defer result.Body.Close()

	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+result.Filename+`"`)
	w.WriteHeader(http.StatusOK)
	if _, err := io.Copy(w, result.Body); err != nil {
		return
	}
}
