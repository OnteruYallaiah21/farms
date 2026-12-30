package finance

import (
	"context"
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

func (r *PostgresRepository) Create(ctx context.Context, entry Entry) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO financial_entries (
			id, farm_id, entry_date, category, description, amount_inr, method, reference, payee, notes, created_by, created_at, version
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
	`, entry.ID, entry.FarmID, entry.EntryDate, entry.Category, entry.Description, entry.AmountINR, entry.Method, entry.Reference, entry.Payee, entry.Notes, entry.CreatedBy, entry.CreatedAt, entry.Version)
	if err != nil {
		return fmt.Errorf("insert financial entry: %w", err)
	}
	return nil
}

func (r *PostgresRepository) List(ctx context.Context, farmID uuid.UUID, params pagination.Params) ([]Entry, int, error) {
	var total int
	if err := database.Conn(ctx, r.pool).QueryRow(ctx, `SELECT COUNT(*) FROM financial_entries WHERE farm_id = $1`, farmID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count financial entries: %w", err)
	}
	rows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT id, farm_id, entry_date, category, description, amount_inr::text, method, reference, payee, notes, created_by, created_at, version
		FROM financial_entries
		WHERE farm_id = $1
		ORDER BY entry_date DESC, created_at DESC
		LIMIT $2 OFFSET $3
	`, farmID, params.PageSize, params.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list financial entries: %w", err)
	}
	defer rows.Close()
	entries := make([]Entry, 0)
	for rows.Next() {
		var entry Entry
		if err := rows.Scan(&entry.ID, &entry.FarmID, &entry.EntryDate, &entry.Category, &entry.Description, &entry.AmountINR, &entry.Method, &entry.Reference, &entry.Payee, &entry.Notes, &entry.CreatedBy, &entry.CreatedAt, &entry.Version); err != nil {
			return nil, 0, err
		}
		entries = append(entries, entry)
	}
	return entries, total, rows.Err()
}
