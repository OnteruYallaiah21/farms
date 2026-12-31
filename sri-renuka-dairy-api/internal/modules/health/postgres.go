package health

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/platform/database"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
	"sri-renuka-dairy-api/internal/shared/pagination"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

const holdSelect = `
	SELECT h.id, h.farm_id, h.animal_id, a.animal_no, a.name, h.restriction_kind, h.reason, h.status,
	       h.started_at, h.released_at, h.release_evidence, h.created_by, h.released_by,
	       h.created_at, h.version
	FROM health_holds h
	INNER JOIN animals a ON a.id = h.animal_id
`

func (r *PostgresRepository) GetAnimal(ctx context.Context, farmID, animalID uuid.UUID) (AnimalRef, error) {
	var animal AnimalRef
	err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT id, animal_no, name, status, milk_eligibility, version
		FROM animals
		WHERE farm_id = $1 AND id = $2
	`, farmID, animalID).Scan(&animal.ID, &animal.AnimalNo, &animal.Name, &animal.Status, &animal.MilkEligibility, &animal.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return AnimalRef{}, ErrAnimalNotFound
	}
	if err != nil {
		return AnimalRef{}, fmt.Errorf("get health animal: %w", err)
	}
	return animal, nil
}

func (r *PostgresRepository) HasActiveHold(ctx context.Context, farmID, animalID uuid.UUID, kind string) (bool, error) {
	var exists bool
	err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM health_holds
			WHERE farm_id = $1 AND animal_id = $2 AND restriction_kind = $3 AND status = 'ACTIVE'
		)
	`, farmID, animalID, kind).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check active hold: %w", err)
	}
	return exists, nil
}

func (r *PostgresRepository) InsertHold(ctx context.Context, item Hold) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO health_holds (
			id, farm_id, animal_id, restriction_kind, reason, status, started_at,
			created_by, created_at, version
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	`, item.ID, item.FarmID, item.AnimalID, item.RestrictionKind, item.Reason, item.Status,
		item.StartedAt, item.CreatedBy, item.CreatedAt, item.Version)
	if err != nil {
		return fmt.Errorf("insert health hold: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetHold(ctx context.Context, farmID, holdID uuid.UUID) (Hold, error) {
	row := database.Conn(ctx, r.pool).QueryRow(ctx, holdSelect+`
		WHERE h.farm_id = $1 AND h.id = $2
	`, farmID, holdID)
	item, err := scanHold(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Hold{}, ErrHoldNotFound
	}
	if err != nil {
		return Hold{}, err
	}
	return item, nil
}

func (r *PostgresRepository) ReleaseHold(ctx context.Context, farmID, holdID, releasedBy uuid.UUID, releasedAt time.Time, evidence string, expectedVersion int) error {
	tag, err := database.Conn(ctx, r.pool).Exec(ctx, `
		UPDATE health_holds
		SET status = 'RELEASED',
		    released_at = $1,
		    release_evidence = $2,
		    released_by = $3,
		    version = version + 1
		WHERE id = $4 AND farm_id = $5 AND status = 'ACTIVE' AND version = $6
	`, releasedAt, evidence, releasedBy, holdID, farmID, expectedVersion)
	if err != nil {
		return fmt.Errorf("release health hold: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrHoldNotActive
	}
	return nil
}

func (r *PostgresRepository) SetMilkEligibility(ctx context.Context, farmID, animalID uuid.UUID, eligibility string, expectedVersion int) error {
	tag, err := database.Conn(ctx, r.pool).Exec(ctx, `
		UPDATE animals
		SET milk_eligibility = $1,
		    updated_at = NOW(),
		    version = version + 1
		WHERE id = $2 AND farm_id = $3 AND version = $4
	`, eligibility, animalID, farmID, expectedVersion)
	if err != nil {
		return fmt.Errorf("set milk eligibility: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.ErrConflict
	}
	return nil
}

func (r *PostgresRepository) ListHolds(ctx context.Context, farmID uuid.UUID, filter ListHoldFilter, params pagination.Params) ([]Hold, int, error) {
	args := []any{farmID}
	where := "WHERE h.farm_id = $1"
	argN := 2
	if filter.AnimalID != nil {
		where += fmt.Sprintf(" AND h.animal_id = $%d", argN)
		args = append(args, *filter.AnimalID)
		argN++
	}
	if filter.Status != "" {
		where += fmt.Sprintf(" AND h.status = $%d", argN)
		args = append(args, filter.Status)
		argN++
	}
	var total int
	if err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT COUNT(*) FROM health_holds h `+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count health holds: %w", err)
	}
	query := holdSelect + where + fmt.Sprintf(`
		ORDER BY h.started_at DESC
		LIMIT $%d OFFSET $%d
	`, argN, argN+1)
	args = append(args, params.PageSize, params.Offset)
	rows, err := database.Conn(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list health holds: %w", err)
	}
	defer rows.Close()
	items := make([]Hold, 0)
	for rows.Next() {
		item, err := scanHold(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func scanHold(row pgx.Row) (Hold, error) {
	var item Hold
	err := row.Scan(
		&item.ID, &item.FarmID, &item.AnimalID, &item.AnimalNo, &item.AnimalName,
		&item.RestrictionKind, &item.Reason, &item.Status, &item.StartedAt, &item.ReleasedAt, &item.ReleaseEvidence,
		&item.CreatedBy, &item.ReleasedBy, &item.CreatedAt, &item.Version,
	)
	if err != nil {
		return Hold{}, fmt.Errorf("scan health hold: %w", err)
	}
	return item, nil
}

func (r *PostgresRepository) InsertTreatment(ctx context.Context, item Treatment) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO treatments (
			id, farm_id, animal_id, medicine, dose, unit, administered_at, withdrawal_until,
			notes, recorded_by, created_at, version
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
	`, item.ID, item.FarmID, item.AnimalID, item.Medicine, item.Dose, item.Unit, item.AdministeredAt,
		item.WithdrawalUntil, item.Notes, item.RecordedBy, item.CreatedAt, item.Version)
	if err != nil {
		return fmt.Errorf("insert treatment: %w", err)
	}
	return nil
}

const treatmentSelect = `
	SELECT t.id, t.farm_id, t.animal_id, a.animal_no, a.name, t.medicine, t.dose::text, t.unit,
	       t.administered_at, t.withdrawal_until, t.notes, t.recorded_by, t.created_at, t.version
	FROM treatments t
	INNER JOIN animals a ON a.id = t.animal_id
`

func (r *PostgresRepository) ListTreatments(ctx context.Context, farmID uuid.UUID, animalID *uuid.UUID, params pagination.Params) ([]Treatment, int, error) {
	args := []any{farmID}
	where := "WHERE t.farm_id = $1"
	argN := 2
	if animalID != nil {
		where += fmt.Sprintf(" AND t.animal_id = $%d", argN)
		args = append(args, *animalID)
		argN++
	}
	var total int
	if err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT COUNT(*) FROM treatments t `+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count treatments: %w", err)
	}
	query := treatmentSelect + where + fmt.Sprintf(`
		ORDER BY t.administered_at DESC
		LIMIT $%d OFFSET $%d
	`, argN, argN+1)
	args = append(args, params.PageSize, params.Offset)
	rows, err := database.Conn(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list treatments: %w", err)
	}
	defer rows.Close()
	items := make([]Treatment, 0)
	for rows.Next() {
		var item Treatment
		if err := rows.Scan(
			&item.ID, &item.FarmID, &item.AnimalID, &item.AnimalNo, &item.AnimalName,
			&item.Medicine, &item.Dose, &item.Unit, &item.AdministeredAt, &item.WithdrawalUntil,
			&item.Notes, &item.RecordedBy, &item.CreatedAt, &item.Version,
		); err != nil {
			return nil, 0, fmt.Errorf("scan treatment: %w", err)
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}
