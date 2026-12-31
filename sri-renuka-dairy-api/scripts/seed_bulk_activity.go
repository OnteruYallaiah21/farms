//go:build ignore

// Generates milk, feed, and daily-activity history for every active buffalo (re-runnable).
package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/config"
)

const (
	farmID     = "11111111-1111-1111-1111-111111111111"
	operatorID = "22222222-2222-2222-2222-222222222222"
	adminID    = "22222222-2222-2222-2222-222222222221"
	bulkRemark = "[bulk] Generated test operations seed"
)

var bulkNS = uuid.MustParse("c0ffee00-0000-4000-8000-000000000001")

func main() {
	ctx := context.Background()
	cfg, err := config.Load()
	if err != nil {
		fail(err)
	}
	days := intEnv("BULK_HISTORY_DAYS", 90)
	if days < 7 {
		days = 7
	}
	if days > 365 {
		days = 365
	}

	pool, err := pgxpool.New(ctx, cfg.Database.DSN())
	if err != nil {
		fail(err)
	}
	defer pool.Close()

	today := farmToday()
	rangeStart := today.AddDate(0, 0, -(days - 1))

	tx, err := pool.Begin(ctx)
	if err != nil {
		fail(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	animalRows, err := tx.Query(ctx, `
		SELECT id::text, animal_no, milk_eligibility
		FROM animals
		WHERE farm_id = $1::uuid AND species = 'BUFFALO' AND status = 'ACTIVE'
		ORDER BY animal_no
	`, farmID)
	if err != nil {
		fail(err)
	}
	type animal struct {
		id       string
		no       string
		milkElig string
	}
	var animals []animal
	for animalRows.Next() {
		var row animal
		if err := animalRows.Scan(&row.id, &row.no, &row.milkElig); err != nil {
			fail(err)
		}
		animals = append(animals, row)
	}
	if err := animalRows.Err(); err != nil {
		fail(err)
	}
	animalRows.Close()
	if len(animals) == 0 {
		fail(fmt.Errorf("no active buffalo animals found; run make seed first"))
	}

	_, err = tx.Exec(ctx, `
		DELETE FROM daily_activities
		WHERE farm_id = $1::uuid AND farm_date >= $2 AND farm_date <= $3
		  AND remarks LIKE '[bulk]%'
	`, farmID, rangeStart, today)
	if err != nil {
		fail(err)
	}
	_, err = tx.Exec(ctx, `
		DELETE FROM feed_entries
		WHERE farm_id = $1::uuid AND farm_date >= $2 AND farm_date <= $3
		  AND feed_name LIKE 'Bulk seed%'
	`, farmID, rangeStart, today)
	if err != nil {
		fail(err)
	}
	_, err = tx.Exec(ctx, `
		DELETE FROM milk_entries
		WHERE farm_id = $1::uuid AND farm_date >= $2 AND farm_date <= $3
		  AND feed_name LIKE 'Bulk seed%'
	`, farmID, rangeStart, today)
	if err != nil {
		fail(err)
	}

	milkCount, feedCount, activityCount := 0, 0, 0
	for _, a := range animals {
		for d := 0; d < days; d++ {
			farmDate := rangeStart.AddDate(0, 0, d)
			for _, session := range []string{"MORNING", "EVENING"} {
				slot := sessionAt(farmDate, session)
				seed := hashSeed(a.no, farmDate, session)

				if a.milkElig == "ELIGIBLE" {
					litres := 4.2 + float64(seed%2800)/1000.0
					if session == "EVENING" {
						litres *= 0.85
					}
					fat := 6.2 + float64(seed%60)/10.0
					tempC := 38.0 + float64(seed%80)/100.0
					milkID := bulkID("milk", a.id, farmDate.Format("2006-01-02"), session)
					_, err = tx.Exec(ctx, `
						INSERT INTO milk_entries (
							id, farm_id, animal_id, farm_date, session, quantity_litres, fat_percent, temperature_c,
							feed_name, feed_qty_kg, status, started_by, milking_started_at,
							submitted_by, submitted_at, collected_at, created_at, version
						) VALUES (
							$1::uuid, $2::uuid, $3::uuid, $4, $5, $6, $7, $8,
							'Bulk seed ration', $9, 'SUBMITTED', $10::uuid, $11,
							$10::uuid, $11, $11, NOW(), 1
						)
						ON CONFLICT (farm_id, animal_id, farm_date, session) DO UPDATE SET
							quantity_litres = EXCLUDED.quantity_litres,
							fat_percent = EXCLUDED.fat_percent,
							temperature_c = EXCLUDED.temperature_c,
							feed_name = EXCLUDED.feed_name,
							feed_qty_kg = EXCLUDED.feed_qty_kg,
							status = EXCLUDED.status,
							submitted_by = EXCLUDED.submitted_by,
							submitted_at = EXCLUDED.submitted_at,
							collected_at = EXCLUDED.collected_at
					`, milkID, farmID, a.id, farmDate, session, litres, fat, tempC, 1.0+float64(seed%80)/100.0, operatorID, slot)
					if err != nil {
						fail(err)
					}
					milkCount++
				}

				feedType := "CONCENTRATE"
				feedLabel := "Bulk seed concentrate"
				qty := 2.0 + float64(seed%150)/100.0
				if session == "EVENING" {
					feedType = "GREEN_FODDER"
					feedLabel = "Bulk seed green fodder"
					qty = 3.5 + float64(seed%200)/100.0
				}
				feedID := bulkID("feed", a.id, farmDate.Format("2006-01-02"), session, feedType)
				_, err = tx.Exec(ctx, `
					INSERT INTO feed_entries (
						id, farm_id, animal_id, farm_date, session, feed_type, feed_name, quantity_kg, status,
						submitted_by, fed_at, submitted_at, created_at, version
					) VALUES (
						$1::uuid, $2::uuid, $3::uuid, $4, $5, $6, $7, $8, 'SUBMITTED',
						$9::uuid, $10, $10, NOW(), 1
					)
					ON CONFLICT (farm_id, animal_id, farm_date, session, feed_type) DO UPDATE SET
						quantity_kg = EXCLUDED.quantity_kg,
						submitted_at = EXCLUDED.submitted_at
				`, feedID, farmID, a.id, farmDate, session, feedType, feedLabel, qty, operatorID, slot)
				if err != nil {
					fail(err)
				}
				feedCount++

				var milkQty *float64
				var fatPct *float64
				if a.milkElig == "ELIGIBLE" {
					l := 4.2 + float64(seed%2800)/1000.0
					if session == "EVENING" {
						l *= 0.85
					}
					f := 6.2 + float64(seed%60)/10.0
					milkQty = &l
					fatPct = &f
				}
				temp := 38.0 + float64(seed%80)/100.0
				actID := bulkID("daily", a.id, farmDate.Format("2006-01-02"), session)
				_, err = tx.Exec(ctx, `
					INSERT INTO daily_activities (
						id, farm_id, animal_id, farm_date, session,
						milk_quantity_litres, fat_percent, temperature_c,
						feed_intake, water_intake, behaviour, abnormal_observed, remarks,
						status, recorded_by, recorded_at, created_at, version
					) VALUES (
						$1::uuid, $2::uuid, $3::uuid, $4, $5,
						$6, $7, $8,
						'NORMAL', 'NORMAL', 'NORMAL', false, $9,
						'SUBMITTED', $10::uuid, $11, NOW(), 1
					)
					ON CONFLICT (farm_id, animal_id, farm_date, session) DO UPDATE SET
						milk_quantity_litres = EXCLUDED.milk_quantity_litres,
						fat_percent = EXCLUDED.fat_percent,
						temperature_c = EXCLUDED.temperature_c,
						remarks = EXCLUDED.remarks
				`, actID, farmID, a.id, farmDate, session, milkQty, fatPct, temp, bulkRemark, operatorID, slot)
				if err != nil {
					fail(err)
				}
				activityCount++
			}
		}
	}

	saleCount, err := seedMonthlySales(ctx, tx, today, 6)
	if err != nil {
		fail(err)
	}
	billCount, err := seedMonthlyApprovedBills(ctx, tx, today, 6)
	if err != nil {
		fail(err)
	}

	if err := tx.Commit(ctx); err != nil {
		fail(err)
	}

	fmt.Printf(
		"Bulk seed OK: %d buffalo, %d days (%s .. %s), milk=%d feed=%d daily=%d sales=%d bills=%d\n",
		len(animals), days, rangeStart.Format("2006-01-02"), today.Format("2006-01-02"),
		milkCount, feedCount, activityCount, saleCount, billCount,
	)
}

func seedMonthlySales(ctx context.Context, tx pgx.Tx, today time.Time, months int) (int, error) {
	count := 0
	for i := 0; i < months; i++ {
		entryDate := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -i, 0)
		amount := 45000 + float64(i*3500)
		id := bulkID("sale", entryDate.Format("2006-01"))
		_, err := tx.Exec(ctx, `
			INSERT INTO financial_entries (
				id, farm_id, entry_date, category, description, amount_inr, method, reference, payee, created_by, created_at, version
			) VALUES (
				$1::uuid, $2::uuid, $3, 'SALE', $4, $5, 'BANK', $6, 'Local milk union', $7::uuid, NOW(), 1
			)
			ON CONFLICT (id) DO UPDATE SET amount_inr = EXCLUDED.amount_inr, entry_date = EXCLUDED.entry_date
		`, id, farmID, entryDate, "[bulk] Monthly milk sales (test)", amount, fmt.Sprintf("BULK-SALE-%s", entryDate.Format("200601")), adminID)
		if err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func seedMonthlyApprovedBills(ctx context.Context, tx pgx.Tx, today time.Time, months int) (int, error) {
	count := 0
	for i := 0; i < months; i++ {
		billDate := time.Date(today.Year(), today.Month(), 8, 0, 0, 0, 0, time.UTC).AddDate(0, -i, 0)
		id := bulkID("bill", billDate.Format("2006-01"))
		amount := 3200 + float64(i*450)
		_, err := tx.Exec(ctx, `
			INSERT INTO operating_bills (
				id, farm_id, vendor_name, bill_date, invoice_no, category, description, total_inr, paid_inr,
				method, receipt_ref, status, submitted_by, submitted_at, created_by, created_at, version
			) VALUES (
				$1::uuid, $2::uuid, 'Bulk Feed Suppliers', $3, $4, 'FEED', '[bulk] Monthly feed stock (test)',
				$5, $5, 'UPI', $6, 'APPROVED', $7::uuid, NOW(), $7::uuid, NOW(), 1
			)
			ON CONFLICT (id) DO UPDATE SET total_inr = EXCLUDED.total_inr, bill_date = EXCLUDED.bill_date, status = EXCLUDED.status
		`, id, farmID, billDate, fmt.Sprintf("BULK-FEED-%s", billDate.Format("200601")), amount, fmt.Sprintf("RCPT-BULK-%s", billDate.Format("200601")), operatorID)
		if err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func bulkID(parts ...string) uuid.UUID {
	return uuid.NewSHA1(bulkNS, []byte(strings.Join(parts, "|")))
}

func hashSeed(animalNo string, day time.Time, session string) int {
	raw := animalNo + day.Format("2006-01-02") + session
	sum := 0
	for i := 0; i < len(raw); i++ {
		sum = sum*31 + int(raw[i])
	}
	if sum < 0 {
		sum = -sum
	}
	return sum
}

func sessionAt(day time.Time, session string) time.Time {
	h, m := 6, 30
	if session == "EVENING" {
		h, m = 17, 45
	}
	return time.Date(day.Year(), day.Month(), day.Day(), h, m, 0, 0, time.FixedZone("IST", 5*3600+1800))
}

func farmToday() time.Time {
	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		loc = time.FixedZone("IST", 5*3600+1800)
	}
	now := time.Now().In(loc)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func intEnv(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return v
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
