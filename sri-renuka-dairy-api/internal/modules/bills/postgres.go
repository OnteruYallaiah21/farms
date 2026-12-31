package bills

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sri-renuka-dairy-api/internal/platform/database"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
	"sri-renuka-dairy-api/internal/shared/pagination"
)

var ErrBillNotFound = apperrors.ErrNotFound

type ListFilter struct {
	Status      string
	SubmittedBy *uuid.UUID
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, bill Bill) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO operating_bills (
			id, farm_id, vendor_name, vendor_phone, bill_date, invoice_no, category, description, total_inr, paid_inr,
			method, receipt_ref, notes, status, submitted_by, submitted_at, created_by, created_at, version
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)
	`, bill.ID, bill.FarmID, bill.VendorName, bill.VendorPhone, bill.BillDate, bill.InvoiceNo, bill.Category, bill.Description, bill.TotalINR, bill.PaidINR,
		bill.Method, bill.ReceiptRef, bill.Notes, bill.Status, bill.SubmittedBy, bill.SubmittedAt, bill.CreatedBy, bill.CreatedAt, bill.Version)
	if err != nil {
		return fmt.Errorf("insert bill: %w", err)
	}
	return nil
}

func (r *PostgresRepository) UpdateEditable(ctx context.Context, bill Bill, operatorID uuid.UUID) error {
	now := time.Now().UTC()
	tag, err := database.Conn(ctx, r.pool).Exec(ctx, `
		UPDATE operating_bills
		SET vendor_name = $5,
		    vendor_phone = $6,
		    bill_date = $7,
		    invoice_no = $8,
		    category = $9,
		    description = $10,
		    total_inr = $11,
		    paid_inr = $12,
		    method = $13,
		    receipt_ref = $14,
		    notes = $15,
		    status = CASE WHEN status = 'RETURNED' THEN 'SUBMITTED' ELSE status END,
		    submitted_by = CASE WHEN status = 'RETURNED' THEN $4 ELSE submitted_by END,
		    submitted_at = CASE WHEN status = 'RETURNED' THEN $16 ELSE submitted_at END,
		    updated_at = NOW(),
		    version = version + 1
		WHERE farm_id = $1 AND id = $2 AND created_by = $4 AND version = $3
		  AND status IN ('DRAFT', 'SUBMITTED', 'RETURNED')
	`, bill.FarmID, bill.ID, bill.Version, operatorID, bill.VendorName, bill.VendorPhone, bill.BillDate, bill.InvoiceNo, bill.Category,
		bill.Description, bill.TotalINR, bill.PaidINR, bill.Method, bill.ReceiptRef, bill.Notes, now)
	if err != nil {
		return fmt.Errorf("update bill: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.ErrConflict
	}
	return nil
}

func (r *PostgresRepository) Get(ctx context.Context, farmID, billID uuid.UUID) (Bill, error) {
	bill, err := scanBill(database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT id, farm_id, vendor_name, vendor_phone, bill_date, invoice_no, category, description, total_inr::text, paid_inr::text,
			method, receipt_ref, notes, status, submitted_by, submitted_at, created_by, created_at, version
		FROM operating_bills
		WHERE farm_id = $1 AND id = $2
	`, farmID, billID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Bill{}, ErrBillNotFound
	}
	if err != nil {
		return Bill{}, err
	}
	decision, err := r.latestDecision(ctx, bill.ID)
	if err != nil {
		return Bill{}, err
	}
	bill.Decision = decision
	return bill, nil
}

func (r *PostgresRepository) List(ctx context.Context, farmID uuid.UUID, filter ListFilter, params pagination.Params) ([]Bill, int, error) {
	where := []string{"farm_id = $1"}
	args := []any{farmID}
	next := 2
	if filter.Status != "" {
		where = append(where, fmt.Sprintf("status = $%d", next))
		args = append(args, filter.Status)
		next++
	}
	if filter.SubmittedBy != nil {
		where = append(where, fmt.Sprintf("created_by = $%d", next))
		args = append(args, *filter.SubmittedBy)
		next++
	}
	clause := strings.Join(where, " AND ")
	var total int
	if err := database.Conn(ctx, r.pool).QueryRow(ctx, `SELECT COUNT(*) FROM operating_bills WHERE `+clause, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count bills: %w", err)
	}
	args = append(args, params.PageSize, params.Offset)
	rows, err := database.Conn(ctx, r.pool).Query(ctx, fmt.Sprintf(`
		SELECT id, farm_id, vendor_name, vendor_phone, bill_date, invoice_no, category, description, total_inr::text, paid_inr::text,
			method, receipt_ref, notes, status, submitted_by, submitted_at, created_by, created_at, version
		FROM operating_bills
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, clause, next, next+1), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list bills: %w", err)
	}
	defer rows.Close()
	bills := make([]Bill, 0)
	for rows.Next() {
		bill, err := scanBill(rows)
		if err != nil {
			return nil, 0, err
		}
		bills = append(bills, bill)
	}
	return bills, total, rows.Err()
}

func (r *PostgresRepository) SaveDecision(ctx context.Context, bill Bill, decision Decision) error {
	tag, err := database.Conn(ctx, r.pool).Exec(ctx, `
		UPDATE operating_bills
		SET status = $1, updated_at = NOW(), version = version + 1
		WHERE id = $2 AND farm_id = $3 AND version = $4 AND status = 'SUBMITTED'
	`, bill.Status, bill.ID, bill.FarmID, bill.Version)
	if err != nil {
		return fmt.Errorf("update bill decision: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.ErrConflict
	}
	_, err = database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO bill_decisions (id, farm_id, bill_id, admin_id, outcome, comment, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
	`, decision.ID, bill.FarmID, bill.ID, decision.AdminID, decision.Outcome, decision.Comment, decision.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert bill decision: %w", err)
	}
	return nil
}

func (r *PostgresRepository) latestDecision(ctx context.Context, billID uuid.UUID) (*Decision, error) {
	var decision Decision
	err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT id, outcome, comment, admin_id, created_at
		FROM bill_decisions
		WHERE bill_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`, billID).Scan(&decision.ID, &decision.Outcome, &decision.Comment, &decision.AdminID, &decision.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &decision, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func (r *PostgresRepository) InsertAttachment(ctx context.Context, attachment Attachment) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO bill_attachments (
			id, farm_id, bill_id, revision, storage_key, media_type, original_name, size_bytes, uploaded_by, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	`, attachment.ID, attachment.FarmID, attachment.BillID, attachment.Revision, attachment.StorageKey, attachment.MediaType,
		attachment.OriginalName, attachment.SizeBytes, attachment.UploadedBy, attachment.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert bill attachment: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetAttachment(ctx context.Context, farmID, billID, fileID uuid.UUID) (Attachment, error) {
	var attachment Attachment
	err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT id, farm_id, bill_id, revision, storage_key, media_type, original_name, size_bytes, uploaded_by, created_at
		FROM bill_attachments
		WHERE farm_id = $1 AND bill_id = $2 AND id = $3
	`, farmID, billID, fileID).Scan(
		&attachment.ID, &attachment.FarmID, &attachment.BillID, &attachment.Revision, &attachment.StorageKey,
		&attachment.MediaType, &attachment.OriginalName, &attachment.SizeBytes, &attachment.UploadedBy, &attachment.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Attachment{}, apperrors.ErrNotFound
	}
	return attachment, err
}

func (r *PostgresRepository) ListAttachments(ctx context.Context, farmID uuid.UUID, billIDs []uuid.UUID) (map[uuid.UUID][]Attachment, error) {
	result := make(map[uuid.UUID][]Attachment)
	if len(billIDs) == 0 {
		return result, nil
	}
	rows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT id, farm_id, bill_id, revision, storage_key, media_type, original_name, size_bytes, uploaded_by, created_at
		FROM bill_attachments
		WHERE farm_id = $1 AND bill_id = ANY($2)
		ORDER BY created_at ASC
	`, farmID, billIDs)
	if err != nil {
		return nil, fmt.Errorf("list bill attachments: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var attachment Attachment
		if err := rows.Scan(
			&attachment.ID, &attachment.FarmID, &attachment.BillID, &attachment.Revision, &attachment.StorageKey,
			&attachment.MediaType, &attachment.OriginalName, &attachment.SizeBytes, &attachment.UploadedBy, &attachment.CreatedAt,
		); err != nil {
			return nil, err
		}
		result[attachment.BillID] = append(result[attachment.BillID], attachment)
	}
	return result, rows.Err()
}

func (r *PostgresRepository) CountAttachments(ctx context.Context, billID uuid.UUID) (int, error) {
	var count int
	if err := database.Conn(ctx, r.pool).QueryRow(ctx, `SELECT COUNT(*) FROM bill_attachments WHERE bill_id = $1`, billID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count bill attachments: %w", err)
	}
	return count, nil
}

func (r *PostgresRepository) SubmitBill(ctx context.Context, farmID, billID, operatorID uuid.UUID) error {
	now := time.Now().UTC()
	tag, err := database.Conn(ctx, r.pool).Exec(ctx, `
		UPDATE operating_bills
		SET status = 'SUBMITTED', submitted_by = $1, submitted_at = $2, version = version + 1
		WHERE id = $3 AND farm_id = $4 AND created_by = $1 AND status = 'DRAFT'
	`, operatorID, now, billID, farmID)
	if err != nil {
		return fmt.Errorf("submit bill: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.ErrConflict
	}
	return nil
}

func scanBill(row scanner) (Bill, error) {
	var bill Bill
	err := row.Scan(
		&bill.ID, &bill.FarmID, &bill.VendorName, &bill.VendorPhone, &bill.BillDate, &bill.InvoiceNo, &bill.Category, &bill.Description,
		&bill.TotalINR, &bill.PaidINR, &bill.Method, &bill.ReceiptRef, &bill.Notes, &bill.Status, &bill.SubmittedBy,
		&bill.SubmittedAt, &bill.CreatedBy, &bill.CreatedAt, &bill.Version,
	)
	return bill, err
}
