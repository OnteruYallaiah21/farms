package reports

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
)

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func (s *Service) Overview(ctx context.Context, actor middleware.Principal) (Overview, error) {
	farmDate := farmToday()
	overview := Overview{
		FarmDate:        farmDate.Format("2006-01-02"),
		MilkTodayLitres: "0",
		RecentArrivals:  []ArrivalSummary{},
		ByOrigin:        map[string]int{},
		ByLifeStage:     map[string]int{},
		BySpecies:       map[string]int{},
	}
	if err := s.pool.QueryRow(ctx, `
		SELECT
			COUNT(*)::int,
			COUNT(*) FILTER (WHERE status = 'ACTIVE')::int,
			COUNT(*) FILTER (WHERE status = 'DRAFT')::int,
			COUNT(*) FILTER (WHERE sex = 'FEMALE')::int,
			COUNT(*) FILTER (WHERE sex = 'MALE')::int,
			COUNT(*) FILTER (WHERE species = 'BUFFALO')::int,
			COUNT(*) FILTER (WHERE species = 'CATTLE')::int,
			COUNT(*) FILTER (WHERE status = 'ACTIVE' AND sex = 'FEMALE' AND milk_eligibility = 'ELIGIBLE')::int,
			COUNT(*) FILTER (WHERE status = 'ACTIVE' AND NOT (sex = 'FEMALE' AND milk_eligibility = 'ELIGIBLE'))::int,
			COUNT(*) FILTER (WHERE life_stage = 'CALF')::int,
			COUNT(*) FILTER (WHERE life_stage = 'GROWING')::int,
			COUNT(*) FILTER (WHERE life_stage = 'ADULT')::int,
			COUNT(*) FILTER (WHERE arrival_date = $2)::int
		FROM animals
		WHERE farm_id = $1
	`, actor.FarmID, farmDate).Scan(
		&overview.AnimalsTotal,
		&overview.ActiveAnimals,
		&overview.DraftAnimals,
		&overview.FemaleAnimals,
		&overview.MaleAnimals,
		&overview.BuffaloAnimals,
		&overview.CattleAnimals,
		&overview.MilkingAnimals,
		&overview.NonMilkingAnimals,
		&overview.CalfAnimals,
		&overview.GrowingAnimals,
		&overview.AdultAnimals,
		&overview.ArrivedToday,
	); err != nil {
		return Overview{}, fmt.Errorf("animal totals: %w", err)
	}

	if err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*)::int, COALESCE(SUM(quantity_litres), 0)::text
		FROM milk_entries
		WHERE farm_id = $1 AND farm_date = $2 AND status = 'SUBMITTED'
	`, actor.FarmID, farmDate).Scan(&overview.MilkTodayEntries, &overview.MilkTodayLitres); err != nil {
		return Overview{}, fmt.Errorf("milk totals: %w", err)
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id, animal_no, name, species, sex, arrival_date, status, milk_eligibility
		FROM animals
		WHERE farm_id = $1
		ORDER BY arrival_date DESC, created_at DESC
		LIMIT 8
	`, actor.FarmID)
	if err != nil {
		return Overview{}, fmt.Errorf("recent arrivals: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item ArrivalSummary
		var arrival time.Time
		if err := rows.Scan(&item.ID, &item.AnimalNo, &item.Name, &item.Species, &item.Sex, &arrival, &item.Status, &item.MilkEligibility); err != nil {
			return Overview{}, err
		}
		item.ArrivalDate = arrival.Format("2006-01-02")
		overview.RecentArrivals = append(overview.RecentArrivals, item)
	}
	if err := rows.Err(); err != nil {
		return Overview{}, err
	}

	if err := s.countGroups(ctx, actor.FarmID, originColumn, overview.ByOrigin); err != nil {
		return Overview{}, err
	}
	if err := s.countGroups(ctx, actor.FarmID, lifeStageColumn, overview.ByLifeStage); err != nil {
		return Overview{}, err
	}
	if err := s.countGroups(ctx, actor.FarmID, speciesColumn, overview.BySpecies); err != nil {
		return Overview{}, err
	}

	if middleware.HasPermission(actor, constants.PermissionFinancialRead) || middleware.HasPermission(actor, constants.PermissionPurchaseRead) {
		var purchaseCount int
		var purchaseTotal, paidTotal, unpaid string
		if err := s.pool.QueryRow(ctx, `
			SELECT
				COUNT(*)::int,
				COALESCE(SUM(p.price_inr), 0)::text,
				COALESCE((
					SELECT SUM(pay.amount_inr) FROM animal_purchase_payments pay WHERE pay.farm_id = $1
				), 0)::text,
				GREATEST(
					COALESCE(SUM(p.price_inr), 0) - COALESCE((
						SELECT SUM(pay.amount_inr) FROM animal_purchase_payments pay WHERE pay.farm_id = $1
					), 0),
					0
				)::text
			FROM animal_purchases p
			WHERE p.farm_id = $1
		`, actor.FarmID).Scan(&purchaseCount, &purchaseTotal, &paidTotal, &unpaid); err != nil {
			return Overview{}, fmt.Errorf("purchase totals: %w", err)
		}
		overview.PurchaseCount = purchaseCount
		overview.PurchaseTotalINR = purchaseTotal
		overview.PaidTotalINR = paidTotal
		overview.UnpaidTotalINR = unpaid
	}
	return overview, nil
}

type groupColumn string

const (
	originColumn    groupColumn = "origin"
	lifeStageColumn groupColumn = "life_stage"
	speciesColumn   groupColumn = "species"
)

func (s *Service) countGroups(ctx context.Context, farmID uuid.UUID, column groupColumn, dest map[string]int) error {
	if column != originColumn && column != lifeStageColumn && column != speciesColumn {
		return fmt.Errorf("unsupported group column")
	}
	query := `SELECT ` + string(column) + `, COUNT(*)::int FROM animals WHERE farm_id = $1 GROUP BY ` + string(column)
	rows, err := s.pool.Query(ctx, query, farmID)
	if err != nil {
		return fmt.Errorf("group animals: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var count int
		if err := rows.Scan(&key, &count); err != nil {
			return err
		}
		dest[key] = count
	}
	return rows.Err()
}

func farmToday() time.Time {
	location, err := time.LoadLocation(constants.BusinessTimezone)
	if err != nil {
		location = time.FixedZone("IST", 5*60*60+30*60)
	}
	now := time.Now().In(location)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}
