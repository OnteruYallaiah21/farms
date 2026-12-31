package milksales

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

var ErrCustomerNotFound = apperrors.ErrNotFound
var ErrSaleNotFound = apperrors.ErrNotFound

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) CreateCustomer(ctx context.Context, customer Customer) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO milk_customers (id, farm_id, name, phone, customer_kind, notes, created_at, version)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`, customer.ID, customer.FarmID, customer.Name, customer.Phone, customer.CustomerKind, customer.Notes,
		customer.CreatedAt, customer.Version)
	if err != nil {
		return fmt.Errorf("insert milk customer: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetCustomer(ctx context.Context, farmID, customerID uuid.UUID) (Customer, error) {
	var c Customer
	err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT id, farm_id, name, phone, customer_kind, notes, created_at, version
		FROM milk_customers
		WHERE farm_id = $1 AND id = $2
	`, farmID, customerID).Scan(&c.ID, &c.FarmID, &c.Name, &c.Phone, &c.CustomerKind, &c.Notes, &c.CreatedAt, &c.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return Customer{}, ErrCustomerNotFound
	}
	if err != nil {
		return Customer{}, fmt.Errorf("get milk customer: %w", err)
	}
	return c, nil
}

func (r *PostgresRepository) ListCustomers(ctx context.Context, farmID uuid.UUID, params pagination.Params) ([]Customer, pagination.Meta, error) {
	rows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT id, farm_id, name, phone, customer_kind, notes, created_at, version
		FROM milk_customers
		WHERE farm_id = $1
		ORDER BY name ASC
		LIMIT $2 OFFSET $3
	`, farmID, params.PageSize, params.Offset)
	if err != nil {
		return nil, pagination.Meta{}, fmt.Errorf("list milk customers: %w", err)
	}
	defer rows.Close()

	customers := make([]Customer, 0, params.PageSize)
	for rows.Next() {
		var c Customer
		if err := rows.Scan(&c.ID, &c.FarmID, &c.Name, &c.Phone, &c.CustomerKind, &c.Notes, &c.CreatedAt, &c.Version); err != nil {
			return nil, pagination.Meta{}, fmt.Errorf("scan milk customer: %w", err)
		}
		customers = append(customers, c)
	}
	if err := rows.Err(); err != nil {
		return nil, pagination.Meta{}, fmt.Errorf("iterate milk customers: %w", err)
	}
	var total int64
	if err := database.Conn(ctx, r.pool).QueryRow(ctx, `SELECT COUNT(*) FROM milk_customers WHERE farm_id = $1`, farmID).Scan(&total); err != nil {
		return nil, pagination.Meta{}, fmt.Errorf("count milk customers: %w", err)
	}
	return customers, pagination.NewMeta(params, int(total)), nil
}

const saleSelect = `
	SELECT s.id, s.farm_id, s.customer_id, c.name, c.phone, c.customer_kind,
	       s.farm_date, s.quantity_litres::text, s.rate_per_litre_inr::text, s.total_inr::text,
	       s.payment_method, s.notes, s.recorded_by, s.recorded_at, s.created_at, s.version
	FROM milk_sales s
	JOIN milk_customers c ON c.id = s.customer_id AND c.farm_id = s.farm_id
`

func scanSale(row pgx.Row) (Sale, error) {
	var s Sale
	err := row.Scan(
		&s.ID, &s.FarmID, &s.CustomerID, &s.CustomerName, &s.CustomerPhone, &s.CustomerKind,
		&s.FarmDate, &s.QuantityLitres, &s.RatePerLitreINR, &s.TotalINR,
		&s.PaymentMethod, &s.Notes, &s.RecordedBy, &s.RecordedAt, &s.CreatedAt, &s.Version,
	)
	return s, err
}

func (r *PostgresRepository) CreateSale(ctx context.Context, sale Sale) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO milk_sales (
			id, farm_id, customer_id, farm_date, quantity_litres, rate_per_litre_inr, total_inr,
			payment_method, notes, recorded_by, recorded_at, created_at, version
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
	`, sale.ID, sale.FarmID, sale.CustomerID, sale.FarmDate, sale.QuantityLitres, sale.RatePerLitreINR,
		sale.TotalINR, sale.PaymentMethod, sale.Notes, sale.RecordedBy, sale.RecordedAt, sale.CreatedAt, sale.Version)
	if err != nil {
		return fmt.Errorf("insert milk sale: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetSale(ctx context.Context, farmID, saleID uuid.UUID) (Sale, error) {
	sale, err := scanSale(database.Conn(ctx, r.pool).QueryRow(ctx, saleSelect+`
		WHERE s.farm_id = $1 AND s.id = $2
	`, farmID, saleID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Sale{}, ErrSaleNotFound
	}
	if err != nil {
		return Sale{}, fmt.Errorf("get milk sale: %w", err)
	}
	return sale, nil
}

func (r *PostgresRepository) ListSales(ctx context.Context, farmID uuid.UUID, farmDate *time.Time, customerID *uuid.UUID, params pagination.Params) ([]Sale, pagination.Meta, error) {
	whereClause := ` WHERE s.farm_id = $1`
	filterArgs := []any{farmID}
	argN := 2
	if farmDate != nil {
		whereClause += fmt.Sprintf(` AND s.farm_date = $%d`, argN)
		filterArgs = append(filterArgs, *farmDate)
		argN++
	}
	if customerID != nil {
		whereClause += fmt.Sprintf(` AND s.customer_id = $%d`, argN)
		filterArgs = append(filterArgs, *customerID)
		argN++
	}
	query := saleSelect + whereClause + fmt.Sprintf(` ORDER BY s.recorded_at DESC LIMIT $%d OFFSET $%d`, argN, argN+1)
	args := append(append([]any{}, filterArgs...), params.PageSize, params.Offset)

	rows, err := database.Conn(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, pagination.Meta{}, fmt.Errorf("list milk sales: %w", err)
	}
	defer rows.Close()

	sales := make([]Sale, 0, params.PageSize)
	for rows.Next() {
		sale, err := scanSale(rows)
		if err != nil {
			return nil, pagination.Meta{}, fmt.Errorf("scan milk sale: %w", err)
		}
		sales = append(sales, sale)
	}
	if err := rows.Err(); err != nil {
		return nil, pagination.Meta{}, fmt.Errorf("iterate milk sales: %w", err)
	}

	countQuery := `SELECT COUNT(*) FROM milk_sales s` + whereClause
	var total int64
	if err := database.Conn(ctx, r.pool).QueryRow(ctx, countQuery, filterArgs...).Scan(&total); err != nil {
		return nil, pagination.Meta{}, fmt.Errorf("count milk sales: %w", err)
	}
	return sales, pagination.NewMeta(params, int(total)), nil
}

func (r *PostgresRepository) UpdateSaleToday(ctx context.Context, sale Sale) error {
	tag, err := database.Conn(ctx, r.pool).Exec(ctx, `
		UPDATE milk_sales
		SET quantity_litres = $1,
		    rate_per_litre_inr = $2,
		    total_inr = $3,
		    payment_method = $4,
		    notes = $5,
		    version = version + 1,
		    recorded_at = NOW()
		WHERE farm_id = $6 AND id = $7 AND version = $8 AND farm_date = $9
	`, sale.QuantityLitres, sale.RatePerLitreINR, sale.TotalINR, sale.PaymentMethod, sale.Notes,
		sale.FarmID, sale.ID, sale.Version, sale.FarmDate)
	if err != nil {
		return fmt.Errorf("update milk sale: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.New(409, "VERSION_CONFLICT", "Sale was updated by another user or is no longer editable", apperrors.ErrConflict)
	}
	return nil
}
