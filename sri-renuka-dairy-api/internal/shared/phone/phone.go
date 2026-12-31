package phone

import (
	"strings"

	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

func Optional(raw, field string) (*string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	var b strings.Builder
	for _, r := range trimmed {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	digits := b.String()
	if len(digits) < 10 || len(digits) > 15 {
		return nil, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   field,
			Message: "Enter a phone number with 10 to 15 digits",
		}})
	}
	return &digits, nil
}
