package animals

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
	return &Handler{
		service:       service,
		idempotency:   idempotencyService,
		maxBodyBytes:  maxBodyBytes,
		maxUploadSize: maxUploadBytes,
	}
}

func (h *Handler) ListSheds(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	sheds, err := h.service.ListSheds(r.Context(), principal.FarmID)
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	data := make([]ShedResponse, 0, len(sheds))
	for _, shed := range sheds {
		data = append(data, ToShedResponse(shed))
	}
	response.JSON(w, r, http.StatusOK, "Sheds retrieved", data)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	filter := ListFilter{
		Query:           strings.TrimSpace(r.URL.Query().Get("q")),
		Status:          strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("status"))),
		Sex:             strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("sex"))),
		Species:         strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("species"))),
		MilkEligibility: strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("milk_eligibility"))),
		ArrivalDate:     strings.TrimSpace(r.URL.Query().Get("arrival_date")),
		LifeStage:       strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("life_stage"))),
	}
	if shedID := strings.TrimSpace(r.URL.Query().Get("shed_id")); shedID != "" {
		parsed, err := uuid.Parse(shedID)
		if err != nil {
			response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "Shed id is invalid", nil)
			return
		}
		filter.ShedID = &parsed
	}
	animals, meta, err := h.service.List(r.Context(), principal.FarmID, filter, pagination.FromRequest(r))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	data := make([]AnimalResponse, 0, len(animals))
	for _, animal := range animals {
		data = append(data, ToAnimalResponse(animal))
	}
	response.Paginated(w, r, data, meta)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	animalID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "Animal id is invalid", nil)
		return
	}
	animal, err := h.service.Get(r.Context(), principal.FarmID, animalID)
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, "Animal retrieved", ToAnimalResponse(animal))
}

func (h *Handler) History(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	animalID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "Animal id is invalid", nil)
		return
	}
	history, err := h.service.History(r.Context(), principal, animalID)
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, "Animal history retrieved", ToHistoryResponse(history))
}

func (h *Handler) GetPurchase(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	animalID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "Animal id is invalid", nil)
		return
	}
	purchase, err := h.service.GetPurchase(r.Context(), principal, animalID)
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	attachments, err := h.service.ListPurchaseAttachments(r.Context(), principal, animalID)
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, "Purchase retrieved", ToPurchaseResponse(purchase, attachments))
}

func (h *Handler) UploadPurchaseAttachment(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	animalID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "Animal id is invalid", nil)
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
			Message: "Attach a purchase bill file",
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
	attachment, err := h.service.UploadPurchaseAttachment(r.Context(), principal, animalID, filename, data, response.RequestID(r))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	name := "bill"
	if attachment.OriginalName != nil {
		name = *attachment.OriginalName
	}
	response.JSON(w, r, http.StatusCreated, "Purchase bill stored", PurchaseAttachmentResponse{
		ID:        attachment.ID.String(),
		Name:      name,
		MediaType: attachment.MediaType,
		Size:      attachment.SizeBytes,
	})
}

func (h *Handler) DownloadPurchaseAttachment(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	animalID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "Animal id is invalid", nil)
		return
	}
	fileID, err := uuid.Parse(chi.URLParam(r, "file_id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "File id is invalid", nil)
		return
	}
	attachment, object, err := h.service.DownloadPurchaseAttachment(r.Context(), principal, animalID, fileID)
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	filename := "purchase-bill"
	if attachment.OriginalName != nil && strings.TrimSpace(*attachment.OriginalName) != "" {
		filename = *attachment.OriginalName
	}
	w.Header().Set("Content-Type", object.ContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.WriteHeader(http.StatusOK)
	_ = streamObject(w, object)
}

func (h *Handler) ListChangeRequests(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	items, meta, err := h.service.ListChangeRequests(r.Context(), principal, r.URL.Query().Get("status"), pagination.FromRequest(r))
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	data := make([]ChangeRequestResponse, 0, len(items))
	for _, item := range items {
		data = append(data, ToChangeRequestResponse(item))
	}
	response.Paginated(w, r, data, meta)
}

func (h *Handler) GetChangeRequest(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	requestID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "Change request id is invalid", nil)
		return
	}
	item, err := h.service.GetChangeRequest(r.Context(), principal, requestID)
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, "Change request retrieved", ToChangeRequestResponse(item))
}

func (h *Handler) CreateChangeRequest(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	var req CreateChangeRequest
	if err := validation.DecodeJSON(w, r, &req, h.maxBodyBytes); err != nil {
		response.Fail(w, r, err)
		return
	}
	if err := validation.Struct(req); err != nil {
		response.Fail(w, r, err)
		return
	}
	idempotency.Write(w, r, h.idempotency, principal, req, http.StatusCreated, "Animal correction submitted", func(ctx context.Context) (any, error) {
		item, err := h.service.CreateChangeRequest(ctx, principal, req, response.RequestID(r))
		if err != nil {
			return nil, err
		}
		return ToChangeRequestResponse(item), nil
	})
}

func (h *Handler) DecideChangeRequest(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	requestID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "Change request id is invalid", nil)
		return
	}
	var req ChangeDecisionRequest
	if err := validation.DecodeJSON(w, r, &req, h.maxBodyBytes); err != nil {
		response.Fail(w, r, err)
		return
	}
	if err := validation.Struct(req); err != nil {
		response.Fail(w, r, err)
		return
	}
	idempotency.Write(w, r, h.idempotency, principal, req, http.StatusOK, "Animal correction decision saved", func(ctx context.Context) (any, error) {
		item, err := h.service.DecideChangeRequest(ctx, principal, requestID, req, response.RequestID(r))
		if err != nil {
			return nil, err
		}
		return ToChangeRequestResponse(item), nil
	})
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	animalID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "Animal id is invalid", nil)
		return
	}
	var req UpdateAnimalRequest
	if err := validation.DecodeJSON(w, r, &req, h.maxBodyBytes); err != nil {
		response.Fail(w, r, err)
		return
	}
	if err := validation.Struct(req); err != nil {
		response.Fail(w, r, err)
		return
	}
	idempotency.Write(w, r, h.idempotency, principal, req, http.StatusOK, "Animal updated", func(ctx context.Context) (any, error) {
		animal, err := h.service.Update(ctx, principal, animalID, req, response.RequestID(r))
		if err != nil {
			return nil, err
		}
		return ToAnimalResponse(animal), nil
	})
}

func (h *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	animalID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "INVALID_ID", "Animal id is invalid", nil)
		return
	}
	var req UpdateAnimalStatusRequest
	if err := validation.DecodeJSON(w, r, &req, h.maxBodyBytes); err != nil {
		response.Fail(w, r, err)
		return
	}
	if err := validation.Struct(req); err != nil {
		response.Fail(w, r, err)
		return
	}
	idempotency.Write(w, r, h.idempotency, principal, req, http.StatusOK, "Animal status saved", func(ctx context.Context) (any, error) {
		animal, err := h.service.UpdateStatus(ctx, principal, animalID, req, response.RequestID(r))
		if err != nil {
			return nil, err
		}
		return ToAnimalResponse(animal), nil
	})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	principal, _ := middleware.PrincipalFromContext(r.Context())
	var req RegisterAnimalRequest
	if err := validation.DecodeJSON(w, r, &req, h.maxBodyBytes); err != nil {
		response.Fail(w, r, err)
		return
	}
	if err := validation.Struct(req); err != nil {
		response.Fail(w, r, err)
		return
	}
	idempotency.Write(w, r, h.idempotency, principal, req, http.StatusCreated, "Animal registered successfully", func(ctx context.Context) (any, error) {
		animal, err := h.service.Register(ctx, principal, req, response.RequestID(r))
		if err != nil {
			return nil, err
		}
		return ToAnimalResponse(animal), nil
	})
}
