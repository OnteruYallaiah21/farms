package animals

import (
	"regexp"
	"strings"
	"time"

	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

var moneyPattern = regexp.MustCompile(`^(?:[1-9][0-9]*|0)(?:\.[0-9]{1,2})?$`)
var weightPattern = regexp.MustCompile(`^(?:[1-9][0-9]*|0)(?:\.[0-9]{1,3})?$`)

func optionalString(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func parseDate(value string) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, ErrInvalidDate
	}
	return parsed, nil
}

func parseOptionalDate(value string) (*time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	parsed, err := parseDate(value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func parseMoney(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if !moneyPattern.MatchString(trimmed) {
		return "", ErrInvalidMoney
	}
	if trimmed == "0" || trimmed == "0.0" || trimmed == "0.00" {
		return "", ErrInvalidMoney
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

func parseOptionalWeight(value string) (*string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil, nil
	}
	if !weightPattern.MatchString(trimmed) || trimmed == "0" || trimmed == "0.0" || trimmed == "0.00" || trimmed == "0.000" {
		return nil, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "initial_weight_kg",
			Message: "initial_weight_kg must be a positive weight",
		}})
	}
	return &trimmed, nil
}

func parsePaidAt(value string) (time.Time, error) {
	trimmed := strings.TrimSpace(value)
	if parsed, err := time.Parse(time.RFC3339, trimmed); err == nil {
		return parsed.UTC(), nil
	}
	parsed, err := parseDate(trimmed)
	if err != nil {
		return time.Time{}, ErrInvalidDate
	}
	return parsed, nil
}
