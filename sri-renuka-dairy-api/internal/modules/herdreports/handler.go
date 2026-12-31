package herdreports

import (
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/modules/idempotency"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
	"sri-renuka-dairy-api/internal/shared/pagination"
	"sri-renuka-dairy-api/internal/shared/response"
)

type Handler struct {
	service       *Service
	idempotency   *idempotency.Service
	maxUploadSize int64
}

func NewHandler(service *Service, idempotencyService *idempotency.Service, maxUploadBytes int64) *Handler {
	if maxUploadBytes <= 0 {
		maxUploadBytes = 10 << 20
	}
	return &Handler{service: service, idempotency: idempotencyService, maxUploadSize: maxUploadBytes}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	items, meta, err := h.service.List(r.Context(), principal, r.URL.Query().Get("kind"), pagination.FromRequest(r))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	data := make([]ReportResponse, 0, len(items))
	for _, item := range items {
		data = append(data, ToResponse(item))
	}
	response.Paginated(w, r, data, meta)
}

func (h *Handler) Image(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	reportID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "Report id is invalid", nil)
		return
	}
	_, object, err := h.service.Image(r.Context(), principal, reportID)
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	defer object.Body.Close()
	w.Header().Set("Content-Type", object.ContentType)
	w.Header().Set("Cache-Control", "private, max-age=60")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, object.Body)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	r.Body = http.MaxBytesReader(w, r.Body, h.maxUploadSize+1<<20)
	if err := r.ParseMultipartForm(h.maxUploadSize + 1<<20); err != nil {
		response.Fail(w, r, apperrors.New(413, "PAYLOAD_TOO_LARGE", "The photo is larger than 10 MB", apperrors.ErrValidation))
		return
	}
	file, _, err := r.FormFile("image")
	if err != nil {
		response.Fail(w, r, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "image",
			Message: "Attach a photo with this report",
		}}))
		return
	}
	defer file.Close()
	image, err := io.ReadAll(io.LimitReader(file, h.maxUploadSize+1))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	input := CreateInput{
		Kind:         r.FormValue("kind"),
		AnimalID:     r.FormValue("animal_id"),
		CalfID:       r.FormValue("calf_id"),
		Notes:        r.FormValue("notes"),
		TemperatureC: r.FormValue("temperature_c"),
		Image:        image,
		ImageHash:    HashImage(image),
		ImageSize:    len(image),
	}
	payload := map[string]any{
		"kind":          strings.ToUpper(strings.TrimSpace(input.Kind)),
		"animal_id":     strings.TrimSpace(input.AnimalID),
		"calf_id":       strings.TrimSpace(input.CalfID),
		"notes":         strings.TrimSpace(input.Notes),
		"temperature_c": strings.TrimSpace(input.TemperatureC),
		"image_hash":    input.ImageHash,
		"image_size":    input.ImageSize,
	}
	idempotency.Write(w, r, h.idempotency, principal, payload, http.StatusCreated, "Herd report submitted", func(ctx context.Context) (any, error) {
		item, err := h.service.Create(ctx, principal, input, response.RequestID(r))
		if err != nil {
			return nil, err
		}
		return ToResponse(item), nil
	})
}
