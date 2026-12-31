package bills

import (
	"context"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/modules/idempotency"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
	"sri-renuka-dairy-api/internal/shared/pagination"
	"sri-renuka-dairy-api/internal/shared/response"
	"sri-renuka-dairy-api/internal/shared/validation"
)

type Handler struct {
	service       *Service
	idempotency   *idempotency.Service
	maxBodyBytes  int64
	maxUploadSize int64
}

func NewHandler(service *Service, idempotencyService *idempotency.Service, maxBodyBytes int64, maxUploadBytes int64) *Handler {
	if maxUploadBytes <= 0 {
		maxUploadBytes = 10 << 20
	}
	return &Handler{service: service, idempotency: idempotencyService, maxBodyBytes: maxBodyBytes, maxUploadSize: maxUploadBytes}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	bills, meta, err := h.service.List(r.Context(), principal, r.URL.Query().Get("status"), pagination.FromRequest(r))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	data := make([]BillResponse, 0, len(bills))
	for _, bill := range bills {
		data = append(data, ToResponse(bill))
	}
	response.Paginated(w, r, data, meta)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	billID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "Bill id is invalid", nil)
		return
	}
	bill, err := h.service.Get(r.Context(), principal, billID)
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, "Bill retrieved", ToResponse(bill))
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	billID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "Bill id is invalid", nil)
		return
	}
	var req UpdateBillRequest
	if err := validation.DecodeJSON(w, r, &req, h.maxBodyBytes); err != nil {
		response.Fail(w, r, err)
		return
	}
	if err := validation.Struct(req); err != nil {
		response.Fail(w, r, err)
		return
	}
	idempotency.Write(w, r, h.idempotency, principal, req, http.StatusOK, "Bill updated", func(ctx context.Context) (any, error) {
		bill, err := h.service.Update(ctx, principal, billID, req, response.RequestID(r))
		if err != nil {
			return nil, err
		}
		return ToResponse(bill), nil
	})
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	var req CreateBillRequest
	if err := validation.DecodeJSON(w, r, &req, h.maxBodyBytes); err != nil {
		response.Fail(w, r, err)
		return
	}
	if err := validation.Struct(req); err != nil {
		response.Fail(w, r, err)
		return
	}
	idempotency.Write(w, r, h.idempotency, principal, req, http.StatusCreated, "Bill saved", func(ctx context.Context) (any, error) {
		bill, err := h.service.Create(ctx, principal, req, response.RequestID(r))
		if err != nil {
			return nil, err
		}
		return ToResponse(bill), nil
	})
}

func (h *Handler) UploadAttachment(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	billID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "Bill id is invalid", nil)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, h.maxUploadSize+1<<20)
	if err := r.ParseMultipartForm(h.maxUploadSize + 1<<20); err != nil {
		response.Fail(w, r, apperrors.New(413, "PAYLOAD_TOO_LARGE", "The file is larger than 10 MB", apperrors.ErrValidation))
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		response.Fail(w, r, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "file",
			Message: "Attach a receipt photo or PDF",
		}}))
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, h.maxUploadSize+1))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	filename := ""
	if header != nil {
		filename = header.Filename
	}
	attachment, err := h.service.UploadAttachment(r.Context(), principal, billID, filename, data, response.RequestID(r))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	name := "receipt"
	if attachment.OriginalName != nil {
		name = *attachment.OriginalName
	}
	response.JSON(w, r, http.StatusCreated, "Bill attachment stored", AttachmentResponse{
		ID:        attachment.ID.String(),
		Name:      name,
		MediaType: attachment.MediaType,
		Size:      attachment.SizeBytes,
	})
}

func (h *Handler) DownloadAttachment(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	billID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "Bill id is invalid", nil)
		return
	}
	fileID, err := uuid.Parse(chi.URLParam(r, "file_id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "File id is invalid", nil)
		return
	}
	_, object, err := h.service.DownloadAttachment(r.Context(), principal, billID, fileID)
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

func (h *Handler) Submit(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	billID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "Bill id is invalid", nil)
		return
	}
	idempotency.Write(w, r, h.idempotency, principal, map[string]string{"bill_id": billID.String()}, http.StatusOK, "Bill submitted", func(ctx context.Context) (any, error) {
		bill, err := h.service.Submit(ctx, principal, billID, response.RequestID(r))
		if err != nil {
			return nil, err
		}
		return ToResponse(bill), nil
	})
}

func (h *Handler) Decide(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	billID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "Bill id is invalid", nil)
		return
	}
	var req DecisionRequest
	if err := validation.DecodeJSON(w, r, &req, h.maxBodyBytes); err != nil {
		response.Fail(w, r, err)
		return
	}
	if err := validation.Struct(req); err != nil {
		response.Fail(w, r, err)
		return
	}
	idempotency.Write(w, r, h.idempotency, principal, req, http.StatusOK, "Bill decision saved", func(ctx context.Context) (any, error) {
		bill, err := h.service.Decide(ctx, principal, billID, req, response.RequestID(r))
		if err != nil {
			return nil, err
		}
		return ToResponse(bill), nil
	})
}
