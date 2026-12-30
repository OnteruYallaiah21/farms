package dailyactivity

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/platform/database"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
	"sri-renuka-dairy-api/internal/shared/pagination"
)

var ErrEntryNotFound = apperrors.ErrNotFound
var ErrAnimalNotFound = apperrors.ErrNotFound
var ErrDuplicateEntry = apperrors.New(409, "CONFLICT", "Daily activity already exists for this animal and period", apperrors.ErrConflict)

type ListFilter struct {
	AnimalID *uuid.UUID
	FarmDate string
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

type animalRef struct {
	ID       uuid.UUID
	AnimalNo string
	Name     *string
	Status   string
}

func (r *PostgresRepository) GetAnimal(ctx context.Context, farmID, animalID uuid.UUID) (animalRef, error) {
	var animal animalRef
	err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT id, animal_no, name, status
		FROM animals
		WHERE farm_id = $1 AND id = $2
	`, farmID, animalID).Scan(&animal.ID, &animal.AnimalNo, &animal.Name, &animal.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return animalRef{}, ErrAnimalNotFound
	}
	if err != nil {
		return animalRef{}, fmt.Errorf("get animal: %w", err)
	}
	return animal, nil
}

func (r *PostgresRepository) Create(ctx context.Context, entry Entry) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO daily_activities (
			id, farm_id, animal_id, farm_date, session,
			milk_quantity_litres, fat_percent, temperature_c, weight_kg,
			feed_intake, water_intake, behaviour, abnormal_observed, abnormal_notes, remarks,
			status, recorded_by, recorded_at, created_at, version
		) VALUES (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20
		)
	`, entry.ID, entry.FarmID, entry.AnimalID, entry.FarmDate, entry.Session,
		entry.MilkQuantityLitres, entry.FatPercent, entry.TemperatureC, entry.WeightKg,
		entry.FeedIntake, entry.WaterIntake, entry.Behaviour, entry.AbnormalObserved, entry.AbnormalNotes, entry.Remarks,
		entry.Status, entry.RecordedBy, entry.RecordedAt, entry.CreatedAt, entry.Version)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrDuplicateEntry
		}
		return fmt.Errorf("insert daily activity: %w", err)
	}
	return nil
}

const entrySelect = `
	SELECT e.id, e.farm_id, e.animal_id, a.animal_no, a.name, e.farm_date, e.session,
		e.milk_quantity_litres::text, e.fat_percent::text, e.temperature_c::text, e.weight_kg::text,
		e.feed_intake, e.water_intake, e.behaviour, e.abnormal_observed, e.abnormal_notes, e.remarks,
		e.status, e.recorded_by, e.recorded_at, e.created_at, e.version
	FROM daily_activities e
	INNER JOIN animals a ON a.id = e.animal_id
`

func (r *PostgresRepository) List(ctx context.Context, farmID uuid.UUID, filter ListFilter, params pagination.Params) ([]Entry, int, error) {
	where := []string{"e.farm_id = $1"}
	args := []any{farmID}
	next := 2
	if filter.AnimalID != nil {
		where = append(where, fmt.Sprintf("e.animal_id = $%d", next))
		args = append(args, *filter.AnimalID)
		next++
	}
	if filter.FarmDate != "" {
		where = append(where, fmt.Sprintf("e.farm_date = $%d", next))
		args = append(args, filter.FarmDate)
		next++
	}
	clause := strings.Join(where, " AND ")
	var total int
	if err := database.Conn(ctx, r.pool).QueryRow(ctx, `SELECT COUNT(*) FROM daily_activities e WHERE `+clause, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count daily activities: %w", err)
	}
	args = append(args, params.PageSize, params.Offset)
	rows, err := database.Conn(ctx, r.pool).Query(ctx, entrySelect+`
		WHERE `+clause+`
		ORDER BY e.farm_date DESC, a.animal_no, e.session
		LIMIT $`+fmt.Sprint(next)+` OFFSET $`+fmt.Sprint(next+1), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list daily activities: %w", err)
	}
	defer rows.Close()
	entries := make([]Entry, 0)
	for rows.Next() {
		entry, err := scanEntry(rows)
		if err != nil {
			return nil, 0, err
		}
		entries = append(entries, entry)
	}
	return entries, total, rows.Err()
}

func scanEntry(row pgx.Row) (Entry, error) {
	var entry Entry
	err := row.Scan(
		&entry.ID, &entry.FarmID, &entry.AnimalID, &entry.AnimalNo, &entry.AnimalName, &entry.FarmDate, &entry.Session,
		&entry.MilkQuantityLitres, &entry.FatPercent, &entry.TemperatureC, &entry.WeightKg,
		&entry.FeedIntake, &entry.WaterIntake, &entry.Behaviour, &entry.AbnormalObserved, &entry.AbnormalNotes, &entry.Remarks,
		&entry.Status, &entry.RecordedBy, &entry.RecordedAt, &entry.CreatedAt, &entry.Version,
	)
	return entry, err
}
