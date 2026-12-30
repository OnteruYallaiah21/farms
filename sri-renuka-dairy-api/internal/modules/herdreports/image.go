package herdreports

import (
	"bytes"

	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

func DetectImage(data []byte) (contentType, extension string, err error) {
	if len(data) < 8 {
		return "", "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "image",
			Message: "Attach a JPG or PNG image",
		}})
	}
	if bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}) {
		return "image/jpeg", ".jpg", nil
	}
	if bytes.HasPrefix(data, []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}) {
		return "image/png", ".png", nil
	}
	return "", "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
		Field:   "image",
		Message: "Attach a JPG or PNG image",
	}})
}
