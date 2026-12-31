package reports

import (
	"fmt"
	"time"
)

const maxAnalyticsSpanMonths = 24

func firstDayOfMonth(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func lastDayOfMonth(value time.Time) time.Time {
	start := firstDayOfMonth(value)
	return start.AddDate(0, 1, -1)
}

func clipDate(value, min, max time.Time) time.Time {
	if value.Before(min) {
		return min
	}
	if value.After(max) {
		return max
	}
	return value
}

func monthKeysBetween(rangeStart, rangeEnd time.Time) []string {
	startMonth := firstDayOfMonth(rangeStart)
	endMonth := firstDayOfMonth(rangeEnd)
	keys := make([]string, 0, maxAnalyticsSpanMonths)
	for cursor := startMonth; !cursor.After(endMonth); cursor = cursor.AddDate(0, 1, 0) {
		keys = append(keys, cursor.Format("2006-01"))
	}
	return keys
}

func monthEffectiveBounds(monthKey string, rangeStart, rangeEnd time.Time) (string, string, error) {
	parsed, err := time.Parse("2006-01", monthKey)
	if err != nil {
		return "", "", fmt.Errorf("month key: %w", err)
	}
	mStart := firstDayOfMonth(parsed)
	mEnd := lastDayOfMonth(mStart)
	effectiveStart := clipDate(mStart, rangeStart, rangeEnd)
	effectiveEnd := clipDate(mEnd, rangeStart, rangeEnd)
	return effectiveStart.Format("2006-01-02"), effectiveEnd.Format("2006-01-02"), nil
}

func normalizeAnalyticsRange(start, end, farmDate time.Time) (time.Time, time.Time, error) {
	start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
	end = time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, time.UTC)
	farmDate = time.Date(farmDate.Year(), farmDate.Month(), farmDate.Day(), 0, 0, 0, 0, time.UTC)
	if end.After(farmDate) {
		end = farmDate
	}
	if end.Before(start) {
		return time.Time{}, time.Time{}, fmt.Errorf("range end before start")
	}
	if len(monthKeysBetween(start, end)) > maxAnalyticsSpanMonths {
		return time.Time{}, time.Time{}, fmt.Errorf("range exceeds %d months", maxAnalyticsSpanMonths)
	}
	return start, end, nil
}

func mergeMonthsInRange(rangeStart, rangeEnd time.Time, milk map[string]MonthAnalytics, sales, expenses map[string]string) ([]MonthAnalytics, error) {
	keys := monthKeysBetween(rangeStart, rangeEnd)
	out := make([]MonthAnalytics, 0, len(keys))
	for _, month := range keys {
		item := milk[month]
		item.Month = month
		if item.MilkLitres == "" {
			item.MilkLitres = "0"
		}
		if v, ok := sales[month]; ok {
			item.SalesINR = v
		} else {
			item.SalesINR = "0"
		}
		if v, ok := expenses[month]; ok {
			item.ExpensesINR = v
		} else {
			item.ExpensesINR = "0"
		}
		startLabel, endLabel, err := monthEffectiveBounds(month, rangeStart, rangeEnd)
		if err != nil {
			return nil, err
		}
		item.MonthStart = startLabel
		item.MonthEnd = endLabel
		out = append(out, item)
	}
	return out, nil
}
