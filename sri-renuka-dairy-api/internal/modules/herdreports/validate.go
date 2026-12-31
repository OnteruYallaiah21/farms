package herdreports

import (
	"strconv"
	"strings"

	"sri-renuka-dairy-api/internal/modules/milk"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

func ParseTemperatureC(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "temperature_c",
			Message: "Enter body temperature in °C for a health issue report",
		}})
	}
	normalized, err := milk.ParseQuantity("temperature_c", trimmed)
	if err != nil {
		return "", err
	}
	parsed, err := strconv.ParseFloat(normalized, 64)
	if err != nil || parsed < 30 || parsed > 45 {
		return "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "temperature_c",
			Message: "temperature_c must be between 30 and 45",
		}})
	}
	return normalized, nil
}
