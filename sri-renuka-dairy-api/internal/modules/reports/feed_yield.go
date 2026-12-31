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

func (s *Service) FeedYield(ctx context.Context, actor middleware.Principal, period string, anchorRaw string) (FeedYield, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator {
		return FeedYield{}, apperrors.ErrPermissionDenied
	}
	period = strings.ToLower(strings.TrimSpace(period))
	if period == "" {
		period = "day"
	}
	switch period {
	case "day", "week", "month", "year":
	default:
		return FeedYield{}, apperrors.New(422, "VALIDATION_ERROR", "period must be day, week, month, or year", apperrors.ErrValidation)
	}

	anchor := farmToday()
	if anchorRaw != "" {
		parsed, err := time.Parse("2006-01-02", anchorRaw)
		if err != nil {
			return FeedYield{}, apperrors.New(422, "VALIDATION_ERROR", "date must be YYYY-MM-DD", apperrors.ErrValidation)
		}
		anchor = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.UTC)
	}
	if anchor.After(farmToday()) {
		anchor = farmToday()
	}

	start, end := milkYieldRange(period, anchor)
	result := FeedYield{
		Period:     period,
		AnchorDate: anchor.Format("2006-01-02"),
		RangeStart: start.Format("2006-01-02"),
		RangeEnd:   end.Format("2006-01-02"),
		Buckets:    []FeedYieldBucket{},
	}

	if err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*)::int, COALESCE(SUM(quantity_kg), 0)::text
		FROM feed_entries
		WHERE farm_id = $1 AND status = 'SUBMITTED' AND farm_date >= $2 AND farm_date <= $3
	`, actor.FarmID, start, end).Scan(&result.TotalEntries, &result.TotalKg); err != nil {
		return FeedYield{}, fmt.Errorf("feed yield total: %w", err)
	}

	buckets, err := s.feedYieldBuckets(ctx, actor.FarmID, period, start, end)
	if err != nil {
		return FeedYield{}, err
	}
	result.Buckets = buckets
	return result, nil
}

func (s *Service) feedYieldBuckets(ctx context.Context, farmID uuid.UUID, period string, start, end time.Time) ([]FeedYieldBucket, error) {
	switch period {
	case "day":
		return s.feedYieldBySession(ctx, farmID, start)
	case "year":
		return s.feedYieldByMonth(ctx, farmID, start, end)
	default:
		return s.feedYieldByDay(ctx, farmID, start, end)
	}
}

func (s *Service) feedYieldBySession(ctx context.Context, farmID uuid.UUID, day time.Time) ([]FeedYieldBucket, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT session, COALESCE(SUM(quantity_kg), 0)::text, COUNT(*)::int
		FROM feed_entries
		WHERE farm_id = $1 AND status = 'SUBMITTED' AND farm_date = $2
		GROUP BY session
		ORDER BY session
	`, farmID, day)
	if err != nil {
		return nil, fmt.Errorf("feed by session: %w", err)
	}
	defer rows.Close()
	order := []string{"MORNING", "MIDDAY", "LUNCH", "EVENING", "OTHER"}
	found := map[string]FeedYieldBucket{}
	for rows.Next() {
		var session, kg string
		var entries int
		if err := rows.Scan(&session, &kg, &entries); err != nil {
			return nil, err
		}
		found[session] = FeedYieldBucket{Label: sessionLabel(session), Kilograms: kg, Entries: entries}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]FeedYieldBucket, 0, len(order))
	for _, key := range order {
		if b, ok := found[key]; ok {
			out = append(out, b)
		} else {
			out = append(out, FeedYieldBucket{Label: sessionLabel(key), Kilograms: "0", Entries: 0})
		}
	}
	return out, nil
}

func (s *Service) feedYieldByDay(ctx context.Context, farmID uuid.UUID, start, end time.Time) ([]FeedYieldBucket, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT farm_date::text, COALESCE(SUM(quantity_kg), 0)::text, COUNT(*)::int
		FROM feed_entries
		WHERE farm_id = $1 AND status = 'SUBMITTED' AND farm_date >= $2 AND farm_date <= $3
		GROUP BY farm_date
		ORDER BY farm_date
	`, farmID, start, end)
	if err != nil {
		return nil, fmt.Errorf("feed by day: %w", err)
	}
	defer rows.Close()
	byDate := map[string]FeedYieldBucket{}
	for rows.Next() {
		var item FeedYieldBucket
		if err := rows.Scan(&item.Date, &item.Kilograms, &item.Entries); err != nil {
			return nil, err
		}
		item.Label = shortDayLabel(item.Date)
		byDate[item.Date] = item
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]FeedYieldBucket, 0)
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01-02")
		if b, ok := byDate[key]; ok {
			out = append(out, b)
		} else {
			out = append(out, FeedYieldBucket{Label: shortDayLabel(key), Date: key, Kilograms: "0", Entries: 0})
		}
	}
	return out, nil
}

func (s *Service) feedYieldByMonth(ctx context.Context, farmID uuid.UUID, start, end time.Time) ([]FeedYieldBucket, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT to_char(date_trunc('month', farm_date), 'YYYY-MM') AS month,
		       COALESCE(SUM(quantity_kg), 0)::text,
		       COUNT(*)::int
		FROM feed_entries
		WHERE farm_id = $1 AND status = 'SUBMITTED' AND farm_date >= $2 AND farm_date <= $3
		GROUP BY 1
		ORDER BY 1
	`, farmID, start, end)
	if err != nil {
		return nil, fmt.Errorf("feed by month: %w", err)
	}
	defer rows.Close()
	byMonth := map[string]FeedYieldBucket{}
	for rows.Next() {
		var month, kg string
		var entries int
		if err := rows.Scan(&month, &kg, &entries); err != nil {
			return nil, err
		}
		byMonth[month] = FeedYieldBucket{Label: monthLabel(month), Date: month + "-01", Kilograms: kg, Entries: entries}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]FeedYieldBucket, 0, 12)
	for month := 1; month <= 12; month++ {
		key := fmt.Sprintf("%04d-%02d", start.Year(), month)
		if b, ok := byMonth[key]; ok {
			out = append(out, b)
		} else {
			out = append(out, FeedYieldBucket{Label: monthLabel(key), Date: key + "-01", Kilograms: "0", Entries: 0})
		}
	}
	return out, nil
}
