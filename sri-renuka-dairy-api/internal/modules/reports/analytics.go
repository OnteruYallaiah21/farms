package reports

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

func (s *Service) Analytics(ctx context.Context, actor middleware.Principal, monthsBack int) (Analytics, error) {
	if monthsBack < 1 {
		monthsBack = 1
	}
	if monthsBack > maxAnalyticsSpanMonths {
		monthsBack = maxAnalyticsSpanMonths
	}
	farmDate := farmToday()
	anchor := firstDayOfMonth(farmDate)
	start := anchor.AddDate(0, -(monthsBack - 1), 0)
	return s.AnalyticsBetween(ctx, actor, start, farmDate)
}

func (s *Service) AnalyticsBetween(ctx context.Context, actor middleware.Principal, rangeStart, rangeEnd time.Time) (Analytics, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator {
		return Analytics{}, apperrors.ErrPermissionDenied
	}
	farmDate := farmToday()
	start, end, err := normalizeAnalyticsRange(rangeStart, rangeEnd, farmDate)
	if err != nil {
		return Analytics{}, err
	}

	dailyStart := end.AddDate(0, 0, -29)
	if dailyStart.Before(start) {
		dailyStart = start
	}

	result := Analytics{
		FarmDate:            farmDate.Format("2006-01-02"),
		RangeStart:          start.Format("2006-01-02"),
		RangeEnd:            end.Format("2006-01-02"),
		Months:              []MonthAnalytics{},
		DailyMilk:           []DayMilkPoint{},
		ExpenseByCategory:   map[string]string{},
		BillsByStatus:       map[string]int{},
		FinancialByCategory: map[string]string{},
	}

	milkByMonth, err := s.monthlyMilk(ctx, actor.FarmID, start, end)
	if err != nil {
		return Analytics{}, err
	}
	salesByMonth := map[string]string{}
	expenseByMonth := map[string]string{}
	if middleware.HasPermission(actor, constants.PermissionFinancialRead) {
		salesByMonth, err = s.monthlyFinancial(ctx, actor.FarmID, start, end, "SALE")
		if err != nil {
			return Analytics{}, err
		}
		expenseByMonth, err = s.monthlyApprovedBills(ctx, actor.FarmID, start, end)
		if err != nil {
			return Analytics{}, err
		}
	}
	result.Months, err = mergeMonthsInRange(start, end, milkByMonth, salesByMonth, expenseByMonth)
	if err != nil {
		return Analytics{}, err
	}

	daily, err := s.dailyMilk(ctx, actor.FarmID, dailyStart, end)
	if err != nil {
		return Analytics{}, err
	}
	result.DailyMilk = daily

	if middleware.HasPermission(actor, constants.PermissionFinancialRead) {
		expCats, err := s.billCategoryTotals(ctx, actor.FarmID, start, end)
		if err != nil {
			return Analytics{}, err
		}
		result.ExpenseByCategory = expCats

		statuses, err := s.billStatusCounts(ctx, actor.FarmID)
		if err != nil {
			return Analytics{}, err
		}
		result.BillsByStatus = statuses
		finCats, err := s.financialCategoryTotals(ctx, actor.FarmID, start, end)
		if err != nil {
			return Analytics{}, err
		}
		result.FinancialByCategory = finCats
	}
	return result, nil
}

func (s *Service) monthlyMilk(ctx context.Context, farmID uuid.UUID, start, end time.Time) (map[string]MonthAnalytics, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT to_char(date_trunc('month', farm_date), 'YYYY-MM') AS month,
		       COALESCE(SUM(quantity_litres), 0)::text,
		       COUNT(*)::int
		FROM milk_entries
		WHERE farm_id = $1 AND status = 'SUBMITTED' AND farm_date >= $2 AND farm_date <= $3
		GROUP BY 1
	`, farmID, start, end)
	if err != nil {
		return nil, fmt.Errorf("monthly milk: %w", err)
	}
	defer rows.Close()
	out := map[string]MonthAnalytics{}
	for rows.Next() {
		var item MonthAnalytics
		if err := rows.Scan(&item.Month, &item.MilkLitres, &item.MilkEntries); err != nil {
			return nil, err
		}
		item.SalesINR = "0"
		item.ExpensesINR = "0"
		out[item.Month] = item
	}
	return out, rows.Err()
}

func (s *Service) monthlyFinancial(ctx context.Context, farmID uuid.UUID, start, end time.Time, category string) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT to_char(date_trunc('month', entry_date), 'YYYY-MM') AS month,
		       COALESCE(SUM(amount_inr), 0)::text
		FROM financial_entries
		WHERE farm_id = $1 AND category = $2 AND entry_date >= $3 AND entry_date <= $4
		GROUP BY 1
	`, farmID, category, start, end)
	if err != nil {
		return nil, fmt.Errorf("monthly financial: %w", err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var month, amount string
		if err := rows.Scan(&month, &amount); err != nil {
			return nil, err
		}
		out[month] = amount
	}
	return out, rows.Err()
}

func (s *Service) monthlyApprovedBills(ctx context.Context, farmID uuid.UUID, start, end time.Time) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT to_char(date_trunc('month', bill_date), 'YYYY-MM') AS month,
		       COALESCE(SUM(total_inr), 0)::text
		FROM operating_bills
		WHERE farm_id = $1 AND status = 'APPROVED' AND bill_date >= $2 AND bill_date <= $3
		GROUP BY 1
	`, farmID, start, end)
	if err != nil {
		return nil, fmt.Errorf("monthly bills: %w", err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var month, amount string
		if err := rows.Scan(&month, &amount); err != nil {
			return nil, err
		}
		out[month] = amount
	}
	return out, rows.Err()
}

func (s *Service) dailyMilk(ctx context.Context, farmID uuid.UUID, start, end time.Time) ([]DayMilkPoint, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT farm_date::text,
		       COALESCE(SUM(quantity_litres), 0)::text,
		       COUNT(*)::int
		FROM milk_entries
		WHERE farm_id = $1 AND status = 'SUBMITTED' AND farm_date >= $2 AND farm_date <= $3
		GROUP BY farm_date
		ORDER BY farm_date
	`, farmID, start, end)
	if err != nil {
		return nil, fmt.Errorf("daily milk: %w", err)
	}
	defer rows.Close()
	points := make([]DayMilkPoint, 0)
	for rows.Next() {
		var item DayMilkPoint
		if err := rows.Scan(&item.Date, &item.Litres, &item.Entries); err != nil {
			return nil, err
		}
		points = append(points, item)
	}
	return points, rows.Err()
}

func (s *Service) billCategoryTotals(ctx context.Context, farmID uuid.UUID, start, end time.Time) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT category, COALESCE(SUM(total_inr), 0)::text
		FROM operating_bills
		WHERE farm_id = $1 AND status = 'APPROVED' AND bill_date >= $2 AND bill_date <= $3
		GROUP BY category
	`, farmID, start, end)
	if err != nil {
		return nil, fmt.Errorf("bill categories: %w", err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var key, val string
		if err := rows.Scan(&key, &val); err != nil {
			return nil, err
		}
		out[key] = val
	}
	return out, rows.Err()
}

func (s *Service) billStatusCounts(ctx context.Context, farmID uuid.UUID) (map[string]int, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT status, COUNT(*)::int FROM operating_bills WHERE farm_id = $1 GROUP BY status
	`, farmID)
	if err != nil {
		return nil, fmt.Errorf("bill status: %w", err)
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var key string
		var count int
		if err := rows.Scan(&key, &count); err != nil {
			return nil, err
		}
		out[key] = count
	}
	return out, rows.Err()
}

func (s *Service) financialCategoryTotals(ctx context.Context, farmID uuid.UUID, start, end time.Time) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT category, COALESCE(SUM(amount_inr), 0)::text
		FROM financial_entries
		WHERE farm_id = $1 AND entry_date >= $2 AND entry_date <= $3
		GROUP BY category
	`, farmID, start, end)
	if err != nil {
		return nil, fmt.Errorf("financial categories: %w", err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var key, val string
		if err := rows.Scan(&key, &val); err != nil {
			return nil, err
		}
		out[key] = val
	}
	return out, rows.Err()
}

// ParseAmount helps tests; exported for package tests if needed.
func ParseAmount(value string) float64 {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return 0
	}
	parsed, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return 0
	}
	return parsed
}
