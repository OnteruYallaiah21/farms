package farms

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/platform/database"
	"sri-renuka-dairy-api/internal/shared/pagination"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, farm Farm) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO farms (id, name, code, timezone, status, created_by, created_at, version)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`, farm.ID, farm.Name, farm.Code, farm.Timezone, farm.Status, farm.CreatedBy, farm.CreatedAt, farm.Version)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrFarmAlreadyExists
		}
		return fmt.Errorf("insert farm: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, farmID uuid.UUID) (Farm, error) {
	return r.scanOne(ctx, `
		SELECT id, name, code, timezone, status, created_by, created_at, updated_by, updated_at, version
		FROM farms WHERE id = $1
	`, farmID)
}

func (r *PostgresRepository) GetByCode(ctx context.Context, code string) (Farm, error) {
	return r.scanOne(ctx, `
		SELECT id, name, code, timezone, status, created_by, created_at, updated_by, updated_at, version
		FROM farms WHERE code = $1
	`, code)
}

func (r *PostgresRepository) ListForUser(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]Farm, int, error) {
	var total int
	if err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT COUNT(*)
		FROM farms f
		INNER JOIN user_farm_memberships m ON m.farm_id = f.id
		WHERE m.user_id = $1
	`, userID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count farms: %w", err)
	}
	rows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT f.id, f.name, f.code, f.timezone, f.status, f.created_by, f.created_at, f.updated_by, f.updated_at, f.version
		FROM farms f
		INNER JOIN user_farm_memberships m ON m.farm_id = f.id
		WHERE m.user_id = $1
		ORDER BY f.name
		LIMIT $2 OFFSET $3
	`, userID, params.PageSize, params.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list farms: %w", err)
	}
	defer rows.Close()
	farms := make([]Farm, 0)
	for rows.Next() {
		farm, err := scanFarm(rows)
		if err != nil {
			return nil, 0, err
		}
		farms = append(farms, farm)
	}
	return farms, total, rows.Err()
}

func (r *PostgresRepository) Update(ctx context.Context, farm Farm) error {
	tag, err := database.Conn(ctx, r.pool).Exec(ctx, `
		UPDATE farms
		SET name = $2, timezone = $3, status = $4, updated_by = $5, updated_at = $6, version = version + 1
		WHERE id = $1 AND version = $7
	`, farm.ID, farm.Name, farm.Timezone, farm.Status, farm.UpdatedBy, farm.UpdatedAt, farm.Version)
	if err != nil {
		return fmt.Errorf("update farm: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrStaleFarmVersion
	}
	return nil
}

func (r *PostgresRepository) IsMember(ctx context.Context, userID, farmID uuid.UUID) (bool, error) {
	var exists bool
	err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM user_farm_memberships WHERE user_id = $1 AND farm_id = $2
		)
	`, userID, farmID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check farm membership: %w", err)
	}
	return exists, nil
}

func (r *PostgresRepository) scanOne(ctx context.Context, query string, arg any) (Farm, error) {
	row := database.Conn(ctx, r.pool).QueryRow(ctx, query, arg)
	farm, err := scanFarm(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Farm{}, ErrFarmNotFound
	}
	return farm, err
}

type scanner interface {
	Scan(dest ...any) error
}

func scanFarm(row scanner) (Farm, error) {
	var farm Farm
	err := row.Scan(&farm.ID, &farm.Name, &farm.Code, &farm.Timezone, &farm.Status, &farm.CreatedBy, &farm.CreatedAt, &farm.UpdatedBy, &farm.UpdatedAt, &farm.Version)
	if err != nil {
		return Farm{}, err
	}
	return farm, nil
}
