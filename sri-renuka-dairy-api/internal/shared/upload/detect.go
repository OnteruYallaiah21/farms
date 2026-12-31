package upload

import (
	"bytes"

	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

// DetectBillReceipt validates JPG, PNG, or PDF bill photos.
func DetectBillReceipt(data []byte) (contentType, extension string, err error) {
	if len(data) < 8 {
		return "", "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "file",
			Message: "Attach a JPG, PNG, or PDF receipt",
		}})
	}
	if bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}) {
		return "image/jpeg", ".jpg", nil
	}
	if bytes.HasPrefix(data, []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}) {
		return "image/png", ".png", nil
	}
	if bytes.HasPrefix(data, []byte("%PDF-")) {
		return "application/pdf", ".pdf", nil
	}
	return "", "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
		Field:   "file",
		Message: "Attach a JPG, PNG, or PDF receipt",
	}})
}
