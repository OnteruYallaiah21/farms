package milksales

import (
	"strconv"
	"strings"

	"sri-renuka-dairy-api/internal/modules/milk"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

func ParseRate(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "rate_per_litre_inr",
			Message: "Enter rate per litre in rupees",
		}})
	}
	rate, err := strconv.ParseFloat(trimmed, 64)
	if err != nil || rate <= 0 || rate > 100000 {
		return "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "rate_per_litre_inr",
			Message: "rate_per_litre_inr must be a positive amount",
		}})
	}
	return strconv.FormatFloat(rate, 'f', 2, 64), nil
}

func ParseLitres(value string) (string, error) {
	return milk.ParseQuantity("quantity_litres", value)
}

func ComputeTotalINR(litres, rate string) (string, error) {
	qty, err := strconv.ParseFloat(litres, 64)
	if err != nil {
		return "", err
	}
	r, err := strconv.ParseFloat(rate, 64)
	if err != nil {
		return "", err
	}
	total := qty * r
	if total <= 0 {
		return "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "total_inr",
			Message: "sale total must be positive",
		}})
	}
	return strconv.FormatFloat(total, 'f', 2, 64), nil
}

func normalizePhone(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func normalizeNotes(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
