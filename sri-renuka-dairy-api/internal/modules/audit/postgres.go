package audit

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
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

func (r *PostgresRepository) Insert(ctx context.Context, entry Entry) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO audit_logs (
			id, farm_id, user_id, module, action, resource_type, resource_id,
			previous_values, updated_values, reason, request_id, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
	`, entry.ID, entry.FarmID, entry.UserID, entry.Module, entry.Action, entry.ResourceType, entry.ResourceID,
		nullableJSON(entry.PreviousValues), nullableJSON(entry.UpdatedValues), entry.Reason, entry.RequestID, entry.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert audit log: %w", err)
	}
	return nil
}

func (r *PostgresRepository) List(ctx context.Context, farmID uuid.UUID, params pagination.Params) ([]Entry, int, error) {
	var total int
	if err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT COUNT(*) FROM audit_logs WHERE farm_id = $1
	`, farmID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count audit logs: %w", err)
	}

	rows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT id, farm_id, user_id, module, action, resource_type, resource_id,
		       previous_values, updated_values, reason, request_id, created_at
		FROM audit_logs
		WHERE farm_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, farmID, params.PageSize, params.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list audit logs: %w", err)
	}
	defer rows.Close()

	entries := make([]Entry, 0)
	for rows.Next() {
		var entry Entry
		if err := rows.Scan(
			&entry.ID, &entry.FarmID, &entry.UserID, &entry.Module, &entry.Action, &entry.ResourceType, &entry.ResourceID,
			&entry.PreviousValues, &entry.UpdatedValues, &entry.Reason, &entry.RequestID, &entry.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan audit log: %w", err)
		}
		entries = append(entries, entry)
	}
	return entries, total, rows.Err()
}

func nullableJSON(raw []byte) any {
	if len(raw) == 0 {
		return nil
	}
	return json.RawMessage(raw)
}
