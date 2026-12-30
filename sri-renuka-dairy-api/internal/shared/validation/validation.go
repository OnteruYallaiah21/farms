package validation

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"

	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

var validate = validator.New(validator.WithRequiredStructEnabled())

func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return apperrors.New(http.StatusRequestEntityTooLarge, "REQUEST_TOO_LARGE", "Request body is too large", err)
		}
		return apperrors.New(http.StatusBadRequest, "MALFORMED_JSON", "Request body is invalid", err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return apperrors.New(http.StatusBadRequest, "MALFORMED_JSON", "Request body must contain a single JSON document", err)
	}
	return nil
}

func Struct(value any) error {
	if err := validate.Struct(value); err != nil {
		var invalid validator.ValidationErrors
		if errors.As(err, &invalid) {
			details := make([]apperrors.FieldError, 0, len(invalid))
			for _, field := range invalid {
				details = append(details, apperrors.FieldError{
					Field:   toSnake(field.Field()),
					Message: fieldMessage(field),
				})
			}
			return apperrors.Validation("Request validation failed", details)
		}
		return apperrors.New(http.StatusBadRequest, "VALIDATION_FAILED", "Request validation failed", err)
	}
	return nil
}

func fieldMessage(field validator.FieldError) string {
	switch field.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", toSnake(field.Field()))
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", toSnake(field.Field()), field.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters", toSnake(field.Field()), field.Param())
	case "oneof":
		return fmt.Sprintf("%s must be one of %s", toSnake(field.Field()), field.Param())
	default:
		return fmt.Sprintf("%s is invalid", toSnake(field.Field()))
	}
}

func toSnake(value string) string {
	var b strings.Builder
	for i, r := range value {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(r + ('a' - 'A'))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
