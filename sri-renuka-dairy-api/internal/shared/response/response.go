package response

import (
	"encoding/json"
	"errors"
	"net/http"

	"sri-renuka-dairy-api/internal/shared/constants"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
	"sri-renuka-dairy-api/internal/shared/pagination"
)

type SuccessBody struct {
	Success    bool             `json:"success"`
	Message    string           `json:"message,omitempty"`
	Data       any              `json:"data,omitempty"`
	Pagination *pagination.Meta `json:"pagination,omitempty"`
	RequestID  string           `json:"request_id"`
}

type ErrorBody struct {
	Success   bool        `json:"success"`
	Error     ErrorDetail `json:"error"`
	RequestID string      `json:"request_id"`
}

type ErrorDetail struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Details []apperrors.FieldError `json:"details,omitempty"`
}

func RequestID(r *http.Request) string {
	if value, ok := r.Context().Value(constants.ContextRequestID).(string); ok {
		return value
	}
	return r.Header.Get(constants.HeaderRequestID)
}

func JSON(w http.ResponseWriter, r *http.Request, status int, message string, data any) {
	write(w, status, SuccessBody{
		Success:   true,
		Message:   message,
		Data:      data,
		RequestID: RequestID(r),
	})
}

func Paginated(w http.ResponseWriter, r *http.Request, data any, meta pagination.Meta) {
	write(w, http.StatusOK, SuccessBody{
		Success:    true,
		Data:       data,
		Pagination: &meta,
		RequestID:  RequestID(r),
	})
}

func Error(w http.ResponseWriter, r *http.Request, status int, code, message string, details []apperrors.FieldError) {
	write(w, status, ErrorBody{
		Success: false,
		Error: ErrorDetail{
			Code:    code,
			Message: message,
			Details: details,
		},
		RequestID: RequestID(r),
	})
}

func Fail(w http.ResponseWriter, r *http.Request, err error) {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		status := appErr.Status
		if status == 0 {
			status = http.StatusInternalServerError
		}
		Error(w, r, status, appErr.Code, appErr.Message, appErr.Details)
		return
	}
	switch {
	case errors.Is(err, apperrors.ErrNotFound):
		Error(w, r, http.StatusNotFound, "NOT_FOUND", "Resource not found", nil)
	case errors.Is(err, apperrors.ErrAlreadyExists):
		Error(w, r, http.StatusConflict, "ALREADY_EXISTS", "Resource already exists", nil)
	case errors.Is(err, apperrors.ErrPermissionDenied):
		Error(w, r, http.StatusForbidden, "PERMISSION_DENIED", "Permission denied", nil)
	case errors.Is(err, apperrors.ErrUnauthenticated), errors.Is(err, apperrors.ErrInvalidToken):
		Error(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "Authentication required", nil)
	case errors.Is(err, apperrors.ErrInvalidCredentials):
		Error(w, r, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid username or password", nil)
	case errors.Is(err, apperrors.ErrAccountDisabled):
		Error(w, r, http.StatusUnauthorized, "ACCOUNT_DISABLED", "Account is disabled", nil)
	case errors.Is(err, apperrors.ErrValidation):
		Error(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "Request validation failed", nil)
	case errors.Is(err, apperrors.ErrConflict), errors.Is(err, apperrors.ErrInvalidState):
		Error(w, r, http.StatusConflict, "CONFLICT", "The request could not be completed", nil)
	case errors.Is(err, apperrors.ErrRateLimited):
		Error(w, r, http.StatusTooManyRequests, "RATE_LIMITED", "Too many requests", nil)
	default:
		Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred", nil)
	}
}

func write(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
