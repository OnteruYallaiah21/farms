package health

import (
	"regexp"
	"strings"

	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

var dosePattern = regexp.MustCompile(`^(?:[1-9][0-9]*|0)(?:\.[0-9]{1,3})?$`)

func parseDose(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if !dosePattern.MatchString(trimmed) {
		return "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "dose",
			Message: "dose must be a positive quantity with up to three decimals",
		}})
	}
	if trimmed == "0" || trimmed == "0.000" {
		return "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field: "dose", Message: "Enter a positive dose",
		}})
	}
	if !strings.Contains(trimmed, ".") {
		return trimmed + ".000", nil
	}
	return trimmed, nil
}
