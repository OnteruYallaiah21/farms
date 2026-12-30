package finance

import (
	"regexp"
	"strings"
	"time"

	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

var moneyPattern = regexp.MustCompile(`^(?:[1-9][0-9]*|0)(?:\.[0-9]{1,2})?$`)

func OptionalString(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func ParseDate(value string) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "date",
			Message: "date is invalid",
		}})
	}
	return parsed, nil
}

func ParseMoney(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if !moneyPattern.MatchString(trimmed) || trimmed == "0" || trimmed == "0.0" || trimmed == "0.00" {
		return "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "amount_inr",
			Message: "amount_inr must be a positive rupee value",
		}})
	}
	if !strings.Contains(trimmed, ".") {
		return trimmed + ".00", nil
	}
	parts := strings.SplitN(trimmed, ".", 2)
	if len(parts[1]) == 1 {
		return parts[0] + "." + parts[1] + "0", nil
	}
	return trimmed, nil
}

func ParsePaid(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "0.00", nil
	}
	if !moneyPattern.MatchString(trimmed) {
		return "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "paid_inr",
			Message: "paid_inr must be a rupee value",
		}})
	}
	if !strings.Contains(trimmed, ".") {
		return trimmed + ".00", nil
	}
	parts := strings.SplitN(trimmed, ".", 2)
	if len(parts[1]) == 1 {
		return parts[0] + "." + parts[1] + "0", nil
	}
	return trimmed, nil
}
