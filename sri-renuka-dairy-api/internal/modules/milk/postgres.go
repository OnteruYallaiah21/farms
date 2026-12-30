package milk

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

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

func (r *PostgresRepository) GetAnimal(ctx context.Context, farmID, animalID uuid.UUID) (AnimalRef, error) {
	var animal AnimalRef
	err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT id, animal_no, name, species, sex, status, milk_eligibility
		FROM animals
		WHERE farm_id = $1 AND id = $2
	`, farmID, animalID).Scan(&animal.ID, &animal.AnimalNo, &animal.Name, &animal.Species, &animal.Sex, &animal.Status, &animal.MilkEligibility)
	if errors.Is(err, pgx.ErrNoRows) {
		return AnimalRef{}, ErrAnimalNotFound
	}
	if err != nil {
		return AnimalRef{}, fmt.Errorf("get milk animal: %w", err)
	}
	return animal, nil
}

func (r *PostgresRepository) Create(ctx context.Context, entry Entry) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO milk_entries (
			id, farm_id, animal_id, farm_date, session, quantity_litres, fat_percent, temperature_c, feed_name, feed_qty_kg,
			status, started_by, milking_started_at, collected_at, submitted_by, submitted_at, created_at, version
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)
	`, entry.ID, entry.FarmID, entry.AnimalID, entry.FarmDate, entry.Session, entry.QuantityLitres, entry.FatPercent,
		entry.TemperatureC, entry.FeedName, entry.FeedQtyKg, entry.Status, entry.StartedBy, entry.MilkingStartedAt, entry.CollectedAt,
		entry.SubmittedBy, entry.SubmittedAt, entry.CreatedAt, entry.Version)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return apperrors.New(409, "CONFLICT", "This animal already has a milk record for that session", apperrors.ErrConflict)
		}
		return fmt.Errorf("insert milk entry: %w", err)
	}
	return nil
}

func (r *PostgresRepository) Complete(ctx context.Context, entry Entry) error {
	tag, err := database.Conn(ctx, r.pool).Exec(ctx, `
		UPDATE milk_entries
		SET quantity_litres = $4,
		    fat_percent = $5,
		    temperature_c = $6,
		    status = 'SUBMITTED',
		    collected_at = $7,
		    submitted_by = $8,
		    submitted_at = $9,
		    version = version + 1
		WHERE farm_id = $1 AND id = $2 AND status = 'STARTED' AND version = $3
	`, entry.FarmID, entry.ID, entry.Version, entry.QuantityLitres, entry.FatPercent, entry.TemperatureC,
		entry.CollectedAt, entry.SubmittedBy, entry.SubmittedAt)
	if err != nil {
		return fmt.Errorf("complete milk entry: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.New(409, "CONFLICT", "This animal already has a submitted milk record for that session", apperrors.ErrConflict)
	}
	return nil
}

func (r *PostgresRepository) UpdateSubmittedToday(ctx context.Context, entry Entry) error {
	tag, err := database.Conn(ctx, r.pool).Exec(ctx, `
		UPDATE milk_entries
		SET quantity_litres = $4,
		    fat_percent = $5,
		    temperature_c = $6,
		    version = version + 1
		WHERE farm_id = $1 AND id = $2 AND status = 'SUBMITTED' AND farm_date = $3 AND version = $7
	`, entry.FarmID, entry.ID, entry.FarmDate, entry.QuantityLitres, entry.FatPercent, entry.TemperatureC, entry.Version)
	if err != nil {
		return fmt.Errorf("update milk entry: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.New(409, "CONFLICT", "This milk record changed or is no longer editable today", apperrors.ErrConflict)
	}
	return nil
}

func (r *PostgresRepository) Get(ctx context.Context, farmID, entryID uuid.UUID) (Entry, error) {
	entry, err := scanEntry(database.Conn(ctx, r.pool).QueryRow(ctx, entrySelect+`
		WHERE e.farm_id = $1 AND e.id = $2
	`, farmID, entryID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Entry{}, ErrEntryNotFound
	}
	if err != nil {
		return Entry{}, err
	}
	return entry, nil
}

func (r *PostgresRepository) GetSession(ctx context.Context, farmID, animalID uuid.UUID, farmDate time.Time, session string) (Entry, error) {
	entry, err := scanEntry(database.Conn(ctx, r.pool).QueryRow(ctx, entrySelect+`
		WHERE e.farm_id = $1 AND e.animal_id = $2 AND e.farm_date = $3 AND e.session = $4
	`, farmID, animalID, farmDate, session))
	if errors.Is(err, pgx.ErrNoRows) {
		return Entry{}, ErrEntryNotFound
	}
	if err != nil {
		return Entry{}, err
	}
	return entry, nil
}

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
	if err := database.Conn(ctx, r.pool).QueryRow(ctx, `SELECT COUNT(*) FROM milk_entries e WHERE `+clause, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count milk entries: %w", err)
	}
	args = append(args, params.PageSize, params.Offset)
	rows, err := database.Conn(ctx, r.pool).Query(ctx, fmt.Sprintf(entrySelect+`
		WHERE %s
		ORDER BY e.farm_date DESC, a.animal_no, e.session
		LIMIT $%d OFFSET $%d
	`, clause, next, next+1), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list milk entries: %w", err)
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

const entrySelect = `
	SELECT e.id, e.farm_id, e.animal_id, a.animal_no, a.name, a.species, e.farm_date, e.session,
		e.quantity_litres::text, e.fat_percent::text, e.temperature_c::text, e.feed_name, e.feed_qty_kg::text, e.status,
		e.started_by, e.milking_started_at, e.collected_at, e.submitted_by, e.submitted_at, e.created_at, e.version
	FROM milk_entries e
	INNER JOIN animals a ON a.id = e.animal_id AND a.farm_id = e.farm_id
`

type scanner interface {
	Scan(dest ...any) error
}

func scanEntry(row scanner) (Entry, error) {
	var entry Entry
	err := row.Scan(
		&entry.ID, &entry.FarmID, &entry.AnimalID, &entry.AnimalNo, &entry.AnimalName, &entry.Species, &entry.FarmDate, &entry.Session,
		&entry.QuantityLitres, &entry.FatPercent, &entry.TemperatureC, &entry.FeedName, &entry.FeedQtyKg, &entry.Status,
		&entry.StartedBy, &entry.MilkingStartedAt, &entry.CollectedAt, &entry.SubmittedBy, &entry.SubmittedAt, &entry.CreatedAt, &entry.Version,
	)
	return entry, err
}
