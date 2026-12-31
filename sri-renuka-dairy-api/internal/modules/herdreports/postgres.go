package herdreports

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/platform/database"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
	"sri-renuka-dairy-api/internal/shared/pagination"
)

var ErrReportNotFound = apperrors.ErrNotFound
var ErrAnimalNotFound = apperrors.ErrNotFound

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

const reportSelect = `
		SELECT r.id, r.farm_id, r.animal_id, a.animal_no, a.name, r.calf_id, c.animal_no, c.name, r.kind, r.notes, r.temperature_c::text, r.farm_date,
		       r.image_key, r.image_content_type, r.image_size_bytes, r.reported_by, r.reported_at, r.created_at, r.version
		FROM herd_reports r
		INNER JOIN animals a ON a.id = r.animal_id
		LEFT JOIN animals c ON c.id = r.calf_id
	`

func (r *PostgresRepository) GetAnimal(ctx context.Context, farmID, animalID uuid.UUID) (AnimalRef, error) {
	var animal AnimalRef
	err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT id, animal_no, name, sex, status, life_stage, dam_id, version
		FROM animals
		WHERE farm_id = $1 AND id = $2
	`, farmID, animalID).Scan(&animal.ID, &animal.AnimalNo, &animal.Name, &animal.Sex, &animal.Status, &animal.LifeStage, &animal.DamID, &animal.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return AnimalRef{}, ErrAnimalNotFound
	}
	if err != nil {
		return AnimalRef{}, fmt.Errorf("get report animal: %w", err)
	}
	return animal, nil
}

func (r *PostgresRepository) UpdateAnimalStatus(ctx context.Context, farmID, animalID, updatedBy uuid.UUID, status string, expectedVersion int) error {
	tag, err := database.Conn(ctx, r.pool).Exec(ctx, `
		UPDATE animals
		SET status = $1,
		    updated_by = $2,
		    updated_at = NOW(),
		    version = version + 1
		WHERE id = $3 AND farm_id = $4 AND version = $5
	`, status, updatedBy, animalID, farmID, expectedVersion)
	if err != nil {
		return fmt.Errorf("update animal status from report: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.ErrConflict
	}
	return nil
}

func (r *PostgresRepository) Create(ctx context.Context, item Report) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO herd_reports (
			id, farm_id, animal_id, calf_id, kind, notes, temperature_c, farm_date, image_key, image_content_type, image_size_bytes,
			reported_by, reported_at, created_at, version
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
	`, item.ID, item.FarmID, item.AnimalID, item.CalfID, item.Kind, item.Notes, item.TemperatureC, item.FarmDate, item.ImageKey, item.ImageContentType,
		item.ImageSizeBytes, item.ReportedBy, item.ReportedAt, item.CreatedAt, item.Version)
	if err != nil {
		return fmt.Errorf("insert herd report: %w", err)
	}
	return nil
}

func (r *PostgresRepository) Get(ctx context.Context, farmID, reportID uuid.UUID) (Report, error) {
	item, err := scanReport(database.Conn(ctx, r.pool).QueryRow(ctx, reportSelect+`
		WHERE r.farm_id = $1 AND r.id = $2
	`, farmID, reportID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Report{}, ErrReportNotFound
	}
	if err != nil {
		return Report{}, err
	}
	return item, nil
}

func (r *PostgresRepository) List(ctx context.Context, farmID uuid.UUID, kind string, params pagination.Params) ([]Report, int, error) {
	where := " WHERE r.farm_id = $1"
	args := []any{farmID}
	if kind != "" {
		where += " AND r.kind = $2"
		args = append(args, kind)
	}
	var total int
	if err := database.Conn(ctx, r.pool).QueryRow(ctx, "SELECT COUNT(*) FROM herd_reports r"+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count herd reports: %w", err)
	}
	args = append(args, params.PageSize, params.Offset)
	limitPlaceholder := len(args) - 1
	offsetPlaceholder := len(args)
	rows, err := database.Conn(ctx, r.pool).Query(ctx, reportSelect+where+fmt.Sprintf(`
		ORDER BY r.reported_at DESC
		LIMIT $%d OFFSET $%d
	`, limitPlaceholder, offsetPlaceholder), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list herd reports: %w", err)
	}
	defer rows.Close()
	items := make([]Report, 0)
	for rows.Next() {
		item, err := scanReport(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanReport(row rowScanner) (Report, error) {
	var item Report
	err := row.Scan(
		&item.ID, &item.FarmID, &item.AnimalID, &item.AnimalNo, &item.AnimalName, &item.CalfID, &item.CalfNo, &item.CalfName, &item.Kind, &item.Notes, &item.TemperatureC, &item.FarmDate,
		&item.ImageKey, &item.ImageContentType, &item.ImageSizeBytes, &item.ReportedBy, &item.ReportedAt, &item.CreatedAt, &item.Version,
	)
	return item, err
}
