package dailyactivity

import (
	"strings"

	"sri-renuka-dairy-api/internal/modules/milk"
)

func NormalizeSession(session string) (string, error) {
	return milk.NormalizeSession(session)
}

func optionalDecimal(field, value string) (*string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil, nil
	}
	if field == "milk_quantity_litres" {
		parsed, err := milk.ParseQuantity(field, trimmed)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}
	if field == "fat_percent" {
		parsed, err := milk.ParseFat(trimmed)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}
	if field == "temperature_c" || field == "weight_kg" {
		parsed, err := milk.ParseQuantity(field, trimmed)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}
	return &trimmed, nil
}
