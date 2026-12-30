package idempotency

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/platform/database"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Reserve(ctx context.Context, record Record) (bool, error) {
	tag, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO request_keys (
			id, farm_id, actor_id, request_key, method, path, payload_hash, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (farm_id, actor_id, request_key) DO NOTHING
	`, record.ID, record.FarmID, record.ActorID, record.RequestKey, record.Method, record.Path, record.PayloadHash, record.CreatedAt)
	if err != nil {
		return false, fmt.Errorf("reserve request key: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

func (r *PostgresRepository) GetForUpdate(ctx context.Context, farmID, actorID uuid.UUID, requestKey string) (Record, error) {
	var record Record
	err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT id, farm_id, actor_id, request_key, method, path, payload_hash,
		       response_status, response_message, response_data, created_at, completed_at
		FROM request_keys
		WHERE farm_id = $1 AND actor_id = $2 AND request_key = $3
		FOR UPDATE
	`, farmID, actorID, requestKey).Scan(
		&record.ID, &record.FarmID, &record.ActorID, &record.RequestKey, &record.Method, &record.Path, &record.PayloadHash,
		&record.ResponseStatus, &record.ResponseMessage, &record.ResponseData, &record.CreatedAt, &record.CompletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Record{}, fmt.Errorf("request key not found after conflict")
	}
	if err != nil {
		return Record{}, fmt.Errorf("load request key: %w", err)
	}
	return record, nil
}

func (r *PostgresRepository) Complete(ctx context.Context, id uuid.UUID, status int, message string, data []byte, completedAt time.Time) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		UPDATE request_keys
		SET response_status = $2,
		    response_message = $3,
		    response_data = $4,
		    completed_at = $5
		WHERE id = $1
	`, id, status, message, data, completedAt)
	if err != nil {
		return fmt.Errorf("complete request key: %w", err)
	}
	return nil
}
