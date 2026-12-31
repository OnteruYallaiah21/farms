package reports

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

func (s *Service) MilkYield(ctx context.Context, actor middleware.Principal, period string, anchorRaw string) (MilkYield, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator {
		return MilkYield{}, apperrors.ErrPermissionDenied
	}
	period = strings.ToLower(strings.TrimSpace(period))
	if period == "" {
		period = "day"
	}
	switch period {
	case "day", "week", "month", "year":
	default:
		return MilkYield{}, apperrors.New(422, "VALIDATION_ERROR", "period must be day, week, month, or year", apperrors.ErrValidation)
	}

	anchor := farmToday()
	if anchorRaw != "" {
		parsed, err := time.Parse("2006-01-02", anchorRaw)
		if err != nil {
			return MilkYield{}, apperrors.New(422, "VALIDATION_ERROR", "date must be YYYY-MM-DD", apperrors.ErrValidation)
		}
		anchor = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.UTC)
	}
	today := farmToday()
	if anchor.After(today) {
		anchor = today
	}

	start, end := milkYieldRange(period, anchor)
	result := MilkYield{
		Period:     period,
		AnchorDate: anchor.Format("2006-01-02"),
		RangeStart: start.Format("2006-01-02"),
		RangeEnd:   end.Format("2006-01-02"),
		Buckets:    []MilkYieldBucket{},
	}

	if err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*)::int, COALESCE(SUM(quantity_litres), 0)::text
		FROM milk_entries
		WHERE farm_id = $1 AND status = 'SUBMITTED' AND farm_date >= $2 AND farm_date <= $3
	`, actor.FarmID, start, end).Scan(&result.TotalEntries, &result.TotalLitres); err != nil {
		return MilkYield{}, fmt.Errorf("milk yield total: %w", err)
	}

	buckets, err := s.milkYieldBuckets(ctx, actor.FarmID, period, start, end)
	if err != nil {
		return MilkYield{}, err
	}
	result.Buckets = buckets
	return result, nil
}

func milkYieldRange(period string, anchor time.Time) (time.Time, time.Time) {
	switch period {
	case "week":
		daysFromMonday := (int(anchor.Weekday()) + 6) % 7
		start := anchor.AddDate(0, 0, -daysFromMonday)
		return start, start.AddDate(0, 0, 6)
	case "month":
		start := time.Date(anchor.Year(), anchor.Month(), 1, 0, 0, 0, 0, time.UTC)
		end := start.AddDate(0, 1, -1)
		return start, end
	case "year":
		start := time.Date(anchor.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
		end := time.Date(anchor.Year(), 12, 31, 0, 0, 0, 0, time.UTC)
		return start, end
	default:
		return anchor, anchor
	}
}

func (s *Service) milkYieldBuckets(ctx context.Context, farmID uuid.UUID, period string, start, end time.Time) ([]MilkYieldBucket, error) {
	switch period {
	case "day":
		return s.milkYieldBySession(ctx, farmID, start)
	case "year":
		return s.milkYieldByMonth(ctx, farmID, start, end)
	default:
		return s.milkYieldByDay(ctx, farmID, start, end)
	}
}

func (s *Service) milkYieldBySession(ctx context.Context, farmID uuid.UUID, day time.Time) ([]MilkYieldBucket, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT session, COALESCE(SUM(quantity_litres), 0)::text, COUNT(*)::int
		FROM milk_entries
		WHERE farm_id = $1 AND status = 'SUBMITTED' AND farm_date = $2
		GROUP BY session
		ORDER BY session
	`, farmID, day)
	if err != nil {
		return nil, fmt.Errorf("milk by session: %w", err)
	}
	defer rows.Close()
	order := []string{"MORNING", "MIDDAY", "LUNCH", "EVENING", "OTHER"}
	found := map[string]MilkYieldBucket{}
	for rows.Next() {
		var session, litres string
		var entries int
		if err := rows.Scan(&session, &litres, &entries); err != nil {
			return nil, err
		}
		found[session] = MilkYieldBucket{Label: sessionLabel(session), Litres: litres, Entries: entries}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]MilkYieldBucket, 0, len(order))
	for _, key := range order {
		if b, ok := found[key]; ok {
			out = append(out, b)
		} else {
			out = append(out, MilkYieldBucket{Label: sessionLabel(key), Litres: "0", Entries: 0})
		}
	}
	return out, nil
}

func sessionLabel(session string) string {
	switch session {
	case "MORNING":
		return "Morning"
	case "EVENING":
		return "Evening"
	default:
		return session
	}
}

func (s *Service) milkYieldByDay(ctx context.Context, farmID uuid.UUID, start, end time.Time) ([]MilkYieldBucket, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT farm_date::text, COALESCE(SUM(quantity_litres), 0)::text, COUNT(*)::int
		FROM milk_entries
		WHERE farm_id = $1 AND status = 'SUBMITTED' AND farm_date >= $2 AND farm_date <= $3
		GROUP BY farm_date
		ORDER BY farm_date
	`, farmID, start, end)
	if err != nil {
		return nil, fmt.Errorf("milk by day: %w", err)
	}
	defer rows.Close()
	byDate := map[string]MilkYieldBucket{}
	for rows.Next() {
		var item MilkYieldBucket
		if err := rows.Scan(&item.Date, &item.Litres, &item.Entries); err != nil {
			return nil, err
		}
		item.Label = shortDayLabel(item.Date)
		byDate[item.Date] = item
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]MilkYieldBucket, 0)
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01-02")
		if b, ok := byDate[key]; ok {
			out = append(out, b)
		} else {
			out = append(out, MilkYieldBucket{Label: shortDayLabel(key), Date: key, Litres: "0", Entries: 0})
		}
	}
	return out, nil
}

func shortDayLabel(iso string) string {
	parsed, err := time.Parse("2006-01-02", iso)
	if err != nil {
		return iso
	}
	return parsed.Format("02 Jan")
}

func (s *Service) milkYieldByMonth(ctx context.Context, farmID uuid.UUID, start, end time.Time) ([]MilkYieldBucket, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT to_char(date_trunc('month', farm_date), 'YYYY-MM') AS month,
		       COALESCE(SUM(quantity_litres), 0)::text,
		       COUNT(*)::int
		FROM milk_entries
		WHERE farm_id = $1 AND status = 'SUBMITTED' AND farm_date >= $2 AND farm_date <= $3
		GROUP BY 1
		ORDER BY 1
	`, farmID, start, end)
	if err != nil {
		return nil, fmt.Errorf("milk by month: %w", err)
	}
	defer rows.Close()
	byMonth := map[string]MilkYieldBucket{}
	for rows.Next() {
		var month, litres string
		var entries int
		if err := rows.Scan(&month, &litres, &entries); err != nil {
			return nil, err
		}
		byMonth[month] = MilkYieldBucket{Label: monthLabel(month), Date: month + "-01", Litres: litres, Entries: entries}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]MilkYieldBucket, 0, 12)
	for month := 1; month <= 12; month++ {
		key := fmt.Sprintf("%04d-%02d", start.Year(), month)
		if b, ok := byMonth[key]; ok {
			out = append(out, b)
		} else {
			out = append(out, MilkYieldBucket{Label: monthLabel(key), Date: key + "-01", Litres: "0", Entries: 0})
		}
	}
	return out, nil
}

func monthLabel(yearMonth string) string {
	parsed, err := time.Parse("2006-01", yearMonth)
	if err != nil {
		return yearMonth
	}
	return parsed.Format("Jan")
}
