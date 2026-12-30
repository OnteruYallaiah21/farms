package milk

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"sri-renuka-dairy-api/internal/shared/constants"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

func ParseTemperatureC(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "temperature_c",
			Message: "Enter animal body temperature in °C",
		}})
	}
	normalized, err := ParseQuantity("temperature_c", trimmed)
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

func sameFarmDate(a, b time.Time) bool {
	return a.Format("2006-01-02") == b.Format("2006-01-02")
}

func FarmToday() time.Time {
	location, err := time.LoadLocation(constants.BusinessTimezone)
	if err != nil {
		location = time.FixedZone("IST", 5*60*60+30*60)
	}
	now := time.Now().In(location)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

var (
	quantityPattern = regexp.MustCompile(`^(?:[1-9][0-9]*|0)(?:\.[0-9]{1,3})?$`)
	fatPattern      = regexp.MustCompile(`^(?:[1-9][0-9]*|0)(?:\.[0-9]{1,2})?$`)
)

func ParseDate(value string) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "farm_date",
			Message: "farm_date is invalid",
		}})
	}
	return parsed, nil
}

func NormalizeSession(value string) (string, error) {
	normalized := strings.ToUpper(strings.TrimSpace(value))
	normalized = strings.ReplaceAll(normalized, "-", "_")
	normalized = strings.ReplaceAll(normalized, " ", "_")
	switch normalized {
	case "MORNING", "AM":
		return "MORNING", nil
	case "MIDDAY", "MID_DAY", "NOON":
		return "MIDDAY", nil
	case "LUNCH", "LUNCHTIME":
		return "LUNCH", nil
	case "EVENING", "PM":
		return "EVENING", nil
	case "OTHER":
		return "OTHER", nil
	default:
		return "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "session",
			Message: "session must be MORNING, MIDDAY, LUNCH, EVENING, or OTHER",
		}})
	}
}

func ParseQuantity(field, value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if !quantityPattern.MatchString(trimmed) {
		return "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   field,
			Message: field + " must be a quantity with up to three decimals",
		}})
	}
	if !strings.Contains(trimmed, ".") {
		return trimmed + ".000", nil
	}
	parts := strings.SplitN(trimmed, ".", 2)
	switch len(parts[1]) {
	case 1:
		return parts[0] + "." + parts[1] + "00", nil
	case 2:
		return parts[0] + "." + parts[1] + "0", nil
	default:
		return trimmed, nil
	}
}

func ParseFat(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if !fatPattern.MatchString(trimmed) {
		return "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "fat_percent",
			Message: "fat_percent must be a percentage with up to two decimals",
		}})
	}
	normalized := trimmed
	if !strings.Contains(trimmed, ".") {
		normalized = trimmed + ".00"
	} else {
		parts := strings.SplitN(trimmed, ".", 2)
		if len(parts[1]) == 1 {
			normalized = parts[0] + "." + parts[1] + "0"
		}
	}
	fat, err := strconv.ParseFloat(normalized, 64)
	if err != nil || fat < 0 || fat > 20 {
		return "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "fat_percent",
			Message: "fat_percent must be between 0 and 20",
		}})
	}
	return normalized, nil
}
