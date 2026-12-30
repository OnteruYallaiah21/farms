package feed

import (
	"regexp"
	"strings"
	"time"

	"sri-renuka-dairy-api/internal/modules/milk"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

var quantityPattern = regexp.MustCompile(`^(?:[1-9][0-9]*|0)(?:\.[0-9]{1,3})?$`)

func FarmToday() time.Time {
	return milk.FarmToday()
}

func sameFarmDate(a, b time.Time) bool {
	return a.Format("2006-01-02") == b.Format("2006-01-02")
}

func ParseDate(value string) (time.Time, error) {
	return milk.ParseDate(value)
}

func NormalizeSession(value string) (string, error) {
	return milk.NormalizeSession(value)
}

func NormalizeFeedType(value string) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "DRY_FODDER", "DRY FODDER":
		return "DRY_FODDER", nil
	case "GREEN_FODDER", "GREEN FODDER":
		return "GREEN_FODDER", nil
	case "CONCENTRATE":
		return "CONCENTRATE", nil
	case "MINERAL_MIX", "MINERAL MIX":
		return "MINERAL_MIX", nil
	case "OTHER":
		return "OTHER", nil
	default:
		return "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "feed_type",
			Message: "feed_type must be DRY_FODDER, GREEN_FODDER, CONCENTRATE, MINERAL_MIX, or OTHER",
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
