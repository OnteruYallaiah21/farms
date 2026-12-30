package feed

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
		SELECT id, animal_no, name, species, status
		FROM animals
		WHERE farm_id = $1 AND id = $2
	`, farmID, animalID).Scan(&animal.ID, &animal.AnimalNo, &animal.Name, &animal.Species, &animal.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return AnimalRef{}, ErrAnimalNotFound
	}
	if err != nil {
		return AnimalRef{}, fmt.Errorf("get feed animal: %w", err)
	}
	return animal, nil
}

func (r *PostgresRepository) Create(ctx context.Context, entry Entry) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO feed_entries (
			id, farm_id, animal_id, farm_date, session, feed_type, feed_name, quantity_kg, leftover_kg, notes,
			status, submitted_by, fed_at, submitted_at, created_at, version
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
	`, entry.ID, entry.FarmID, entry.AnimalID, entry.FarmDate, entry.Session, entry.FeedType, entry.FeedName,
		entry.QuantityKg, entry.LeftoverKg, entry.Notes, entry.Status, entry.SubmittedBy, entry.FedAt,
		entry.SubmittedAt, entry.CreatedAt, entry.Version)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return apperrors.New(409, "CONFLICT", "This animal already has a submitted feed record for that type and session", apperrors.ErrConflict)
		}
		return fmt.Errorf("insert feed entry: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetSession(ctx context.Context, farmID, animalID uuid.UUID, farmDate time.Time, session, feedType string) (Entry, error) {
	entry, err := scanEntry(database.Conn(ctx, r.pool).QueryRow(ctx, entrySelect+`
		WHERE e.farm_id = $1 AND e.animal_id = $2 AND e.farm_date = $3 AND e.session = $4 AND e.feed_type = $5
	`, farmID, animalID, farmDate, session, feedType))
	if errors.Is(err, pgx.ErrNoRows) {
		return Entry{}, ErrEntryNotFound
	}
	if err != nil {
		return Entry{}, err
	}
	return entry, nil
}

func (r *PostgresRepository) UpdateSubmittedToday(ctx context.Context, entry Entry) error {
	tag, err := database.Conn(ctx, r.pool).Exec(ctx, `
		UPDATE feed_entries
		SET quantity_kg = $4,
		    leftover_kg = $5,
		    notes = $6,
		    feed_name = $7,
		    version = version + 1
		WHERE farm_id = $1 AND id = $2 AND status = 'SUBMITTED' AND farm_date = $3 AND version = $8
	`, entry.FarmID, entry.ID, entry.FarmDate, entry.QuantityKg, entry.LeftoverKg, entry.Notes, entry.FeedName, entry.Version)
	if err != nil {
		return fmt.Errorf("update feed entry: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.New(409, "CONFLICT", "This feed record changed or is no longer editable today", apperrors.ErrConflict)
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
	if err := database.Conn(ctx, r.pool).QueryRow(ctx, `SELECT COUNT(*) FROM feed_entries e WHERE `+clause, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count feed entries: %w", err)
	}
	args = append(args, params.PageSize, params.Offset)
	rows, err := database.Conn(ctx, r.pool).Query(ctx, fmt.Sprintf(entrySelect+`
		WHERE %s
		ORDER BY e.farm_date DESC, a.animal_no, e.session, e.feed_type
		LIMIT $%d OFFSET $%d
	`, clause, next, next+1), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list feed entries: %w", err)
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
		e.feed_type, e.feed_name, e.quantity_kg::text, e.leftover_kg::text, e.notes, e.status,
		e.submitted_by, e.fed_at, e.submitted_at, e.created_at, e.version
	FROM feed_entries e
	INNER JOIN animals a ON a.id = e.animal_id AND a.farm_id = e.farm_id
`

type scanner interface {
	Scan(dest ...any) error
}

func scanEntry(row scanner) (Entry, error) {
	var entry Entry
	err := row.Scan(
		&entry.ID, &entry.FarmID, &entry.AnimalID, &entry.AnimalNo, &entry.AnimalName, &entry.Species, &entry.FarmDate, &entry.Session,
		&entry.FeedType, &entry.FeedName, &entry.QuantityKg, &entry.LeftoverKg, &entry.Notes, &entry.Status,
		&entry.SubmittedBy, &entry.FedAt, &entry.SubmittedAt, &entry.CreatedAt, &entry.Version,
	)
	return entry, err
}
