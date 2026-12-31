package animals

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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

func (r *PostgresRepository) ListSheds(ctx context.Context, farmID uuid.UUID) ([]Shed, error) {
	rows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT id, farm_id, name, kind, status
		FROM sheds
		WHERE farm_id = $1 AND status = 'ACTIVE'
		ORDER BY name
	`, farmID)
	if err != nil {
		return nil, fmt.Errorf("list sheds: %w", err)
	}
	defer rows.Close()
	sheds := make([]Shed, 0)
	for rows.Next() {
		var shed Shed
		if err := rows.Scan(&shed.ID, &shed.FarmID, &shed.Name, &shed.Kind, &shed.Status); err != nil {
			return nil, err
		}
		sheds = append(sheds, shed)
	}
	return sheds, rows.Err()
}

func (r *PostgresRepository) GetShed(ctx context.Context, farmID, shedID uuid.UUID) (Shed, error) {
	var shed Shed
	err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT id, farm_id, name, kind, status
		FROM sheds
		WHERE farm_id = $1 AND id = $2
	`, farmID, shedID).Scan(&shed.ID, &shed.FarmID, &shed.Name, &shed.Kind, &shed.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return Shed{}, ErrShedNotFound
	}
	if err != nil {
		return Shed{}, fmt.Errorf("get shed: %w", err)
	}
	return shed, nil
}

func (r *PostgresRepository) CreateAnimal(ctx context.Context, animal Animal) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO animals (
			id, farm_id, animal_no, ear_tag, name, species, sex, breed, life_stage,
			dob, age_years, age_months, age_as_of, origin, arrival_date, dam_id, shed_id,
			colour, marks, initial_weight_kg, milk_eligibility, status, created_by, created_at, version
		) VALUES (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25
		)
	`, animal.ID, animal.FarmID, animal.AnimalNo, animal.EarTag, animal.Name, animal.Species, animal.Sex, animal.Breed, animal.LifeStage,
		animal.DOB, animal.AgeYears, animal.AgeMonths, animal.AgeAsOf, animal.Origin, animal.ArrivalDate, animal.DamID, animal.ShedID,
		animal.Colour, animal.Marks, animal.InitialWeightKg, animal.MilkEligibility, animal.Status, animal.CreatedBy, animal.CreatedAt, animal.Version)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrAnimalExists
		}
		return fmt.Errorf("insert animal: %w", err)
	}
	return nil
}

func (r *PostgresRepository) CreatePurchase(ctx context.Context, purchase Purchase) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO animal_purchases (
			id, farm_id, animal_id, seller_name, seller_phone, seller_village, purchase_date, price_inr, invoice_no, version, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,NOW())
	`, purchase.ID, purchase.FarmID, purchase.AnimalID, purchase.SellerName, purchase.SellerPhone, purchase.SellerVillage, purchase.PurchaseDate, purchase.PriceINR, purchase.InvoiceNo, purchase.Version)
	if err != nil {
		return fmt.Errorf("insert purchase: %w", err)
	}
	for _, cost := range purchase.Costs {
		if _, err := database.Conn(ctx, r.pool).Exec(ctx, `
			INSERT INTO animal_purchase_costs (id, purchase_id, cost_type, payee, amount_inr)
			VALUES ($1,$2,$3,$4,$5)
		`, uuid.New(), purchase.ID, cost.Type, cost.Payee, cost.AmountINR); err != nil {
			return fmt.Errorf("insert purchase cost: %w", err)
		}
	}
	for _, payment := range purchase.Payments {
		if _, err := database.Conn(ctx, r.pool).Exec(ctx, `
			INSERT INTO animal_purchase_payments (id, farm_id, purchase_id, payee, amount_inr, method, reference, paid_at, created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NOW())
		`, payment.ID, purchase.FarmID, purchase.ID, payment.Payee, payment.AmountINR, payment.Method, payment.Reference, payment.PaidAt); err != nil {
			return fmt.Errorf("insert purchase payment: %w", err)
		}
	}
	return nil
}

func (r *PostgresRepository) GetAnimal(ctx context.Context, farmID, animalID uuid.UUID) (Animal, error) {
	animal, err := r.scanAnimal(ctx, `
		SELECT a.id, a.farm_id, a.animal_no, a.ear_tag, a.name, a.species, a.sex, a.breed, a.life_stage,
			a.dob, a.age_years, a.age_months, a.age_as_of, a.origin, a.arrival_date, a.dam_id, a.shed_id, s.name,
			a.colour, a.marks, a.initial_weight_kg::text, a.milk_eligibility, a.status, a.created_by, a.created_at, a.updated_at, a.version
		FROM animals a
		INNER JOIN sheds s ON s.id = a.shed_id
		WHERE a.farm_id = $1 AND a.id = $2
	`, farmID, animalID)
	if err != nil {
		return Animal{}, err
	}
	return animal, nil
}

func (r *PostgresRepository) AnimalExists(ctx context.Context, farmID, animalID uuid.UUID) (bool, error) {
	var exists bool
	err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM animals WHERE farm_id = $1 AND id = $2)
	`, farmID, animalID).Scan(&exists)
	return exists, err
}

func (r *PostgresRepository) GetPurchase(ctx context.Context, farmID, animalID uuid.UUID) (Purchase, error) {
	var purchase Purchase
	err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT id, farm_id, animal_id, seller_name, seller_phone, seller_village, purchase_date, price_inr::text, invoice_no, version
		FROM animal_purchases
		WHERE farm_id = $1 AND animal_id = $2
	`, farmID, animalID).Scan(
		&purchase.ID, &purchase.FarmID, &purchase.AnimalID, &purchase.SellerName, &purchase.SellerPhone, &purchase.SellerVillage,
		&purchase.PurchaseDate, &purchase.PriceINR, &purchase.InvoiceNo, &purchase.Version,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Purchase{}, ErrPurchaseNotFound
	}
	if err != nil {
		return Purchase{}, fmt.Errorf("get purchase: %w", err)
	}
	costRows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT cost_type, payee, amount_inr::text
		FROM animal_purchase_costs
		WHERE purchase_id = $1
		ORDER BY cost_type
	`, purchase.ID)
	if err != nil {
		return Purchase{}, fmt.Errorf("list purchase costs: %w", err)
	}
	defer costRows.Close()
	purchase.Costs = make([]PurchaseCost, 0)
	for costRows.Next() {
		var cost PurchaseCost
		if err := costRows.Scan(&cost.Type, &cost.Payee, &cost.AmountINR); err != nil {
			return Purchase{}, err
		}
		purchase.Costs = append(purchase.Costs, cost)
	}
	if err := costRows.Err(); err != nil {
		return Purchase{}, err
	}
	paymentRows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT id, payee, amount_inr::text, method, reference, paid_at
		FROM animal_purchase_payments
		WHERE purchase_id = $1
		ORDER BY paid_at
	`, purchase.ID)
	if err != nil {
		return Purchase{}, fmt.Errorf("list purchase payments: %w", err)
	}
	defer paymentRows.Close()
	purchase.Payments = make([]PurchasePayment, 0)
	for paymentRows.Next() {
		var payment PurchasePayment
		if err := paymentRows.Scan(&payment.ID, &payment.Payee, &payment.AmountINR, &payment.Method, &payment.Reference, &payment.PaidAt); err != nil {
			return Purchase{}, err
		}
		purchase.Payments = append(purchase.Payments, payment)
	}
	return purchase, paymentRows.Err()
}

func (r *PostgresRepository) InsertPurchaseAttachment(ctx context.Context, attachment PurchaseAttachment) error {
	_, err := database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO animal_purchase_attachments (
			id, farm_id, purchase_id, storage_key, media_type, original_name, size_bytes, uploaded_by, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, attachment.ID, attachment.FarmID, attachment.PurchaseID, attachment.StorageKey, attachment.MediaType,
		attachment.OriginalName, attachment.SizeBytes, attachment.UploadedBy, attachment.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert purchase attachment: %w", err)
	}
	return nil
}

func (r *PostgresRepository) ListPurchaseAttachments(ctx context.Context, farmID, purchaseID uuid.UUID) ([]PurchaseAttachment, error) {
	rows, err := database.Conn(ctx, r.pool).Query(ctx, `
		SELECT id, farm_id, purchase_id, storage_key, media_type, original_name, size_bytes, uploaded_by, created_at
		FROM animal_purchase_attachments
		WHERE farm_id = $1 AND purchase_id = $2
		ORDER BY created_at
	`, farmID, purchaseID)
	if err != nil {
		return nil, fmt.Errorf("list purchase attachments: %w", err)
	}
	defer rows.Close()
	items := make([]PurchaseAttachment, 0)
	for rows.Next() {
		var item PurchaseAttachment
		if err := rows.Scan(
			&item.ID, &item.FarmID, &item.PurchaseID, &item.StorageKey, &item.MediaType,
			&item.OriginalName, &item.SizeBytes, &item.UploadedBy, &item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PostgresRepository) GetPurchaseAttachment(ctx context.Context, farmID, purchaseID, fileID uuid.UUID) (PurchaseAttachment, error) {
	var item PurchaseAttachment
	err := database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT id, farm_id, purchase_id, storage_key, media_type, original_name, size_bytes, uploaded_by, created_at
		FROM animal_purchase_attachments
		WHERE farm_id = $1 AND purchase_id = $2 AND id = $3
	`, farmID, purchaseID, fileID).Scan(
		&item.ID, &item.FarmID, &item.PurchaseID, &item.StorageKey, &item.MediaType,
		&item.OriginalName, &item.SizeBytes, &item.UploadedBy, &item.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return PurchaseAttachment{}, apperrors.ErrNotFound
	}
	if err != nil {
		return PurchaseAttachment{}, fmt.Errorf("get purchase attachment: %w", err)
	}
	return item, nil
}

func (r *PostgresRepository) ListAnimals(ctx context.Context, farmID uuid.UUID, filter ListFilter, params pagination.Params) ([]Animal, int, error) {
	where := []string{"a.farm_id = $1"}
	args := []any{farmID}
	next := 2
	if filter.Query != "" {
		where = append(where, fmt.Sprintf("(a.animal_no ILIKE $%d OR COALESCE(a.ear_tag,'') ILIKE $%d OR COALESCE(a.name,'') ILIKE $%d)", next, next, next))
		args = append(args, "%"+filter.Query+"%")
		next++
	}
	if filter.ShedID != nil {
		where = append(where, fmt.Sprintf("a.shed_id = $%d", next))
		args = append(args, *filter.ShedID)
		next++
	}
	if filter.Status != "" {
		where = append(where, fmt.Sprintf("a.status = $%d", next))
		args = append(args, filter.Status)
		next++
	}
	if filter.Sex != "" {
		where = append(where, fmt.Sprintf("a.sex = $%d", next))
		args = append(args, filter.Sex)
		next++
	}
	if filter.Species != "" {
		where = append(where, fmt.Sprintf("a.species = $%d", next))
		args = append(args, filter.Species)
		next++
	}
	if filter.MilkEligibility != "" {
		where = append(where, fmt.Sprintf("a.milk_eligibility = $%d", next))
		args = append(args, filter.MilkEligibility)
		next++
	}
	if filter.ArrivalDate != "" {
		where = append(where, fmt.Sprintf("a.arrival_date = $%d", next))
		args = append(args, filter.ArrivalDate)
		next++
	}
	if filter.LifeStage != "" {
		where = append(where, fmt.Sprintf("a.life_stage = $%d", next))
		args = append(args, filter.LifeStage)
		next++
	}
	clause := strings.Join(where, " AND ")
	var total int
	if err := database.Conn(ctx, r.pool).QueryRow(ctx, `SELECT COUNT(*) FROM animals a WHERE `+clause, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count animals: %w", err)
	}
	args = append(args, params.PageSize, params.Offset)
	rows, err := database.Conn(ctx, r.pool).Query(ctx, fmt.Sprintf(`
		SELECT a.id, a.farm_id, a.animal_no, a.ear_tag, a.name, a.species, a.sex, a.breed, a.life_stage,
			a.dob, a.age_years, a.age_months, a.age_as_of, a.origin, a.arrival_date, a.dam_id, a.shed_id, s.name,
			a.colour, a.marks, a.initial_weight_kg::text, a.milk_eligibility, a.status, a.created_by, a.created_at, a.updated_at, a.version
		FROM animals a
		INNER JOIN sheds s ON s.id = a.shed_id
		WHERE %s
		ORDER BY a.animal_no
		LIMIT $%d OFFSET $%d
	`, clause, next, next+1), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list animals: %w", err)
	}
	defer rows.Close()
	animals := make([]Animal, 0)
	for rows.Next() {
		animal, err := scanAnimalRow(rows)
		if err != nil {
			return nil, 0, err
		}
		animals = append(animals, animal)
	}
	return animals, total, rows.Err()
}

func (r *PostgresRepository) scanAnimal(ctx context.Context, query string, args ...any) (Animal, error) {
	rows, err := database.Conn(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return Animal{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		return Animal{}, ErrAnimalNotFound
	}
	return scanAnimalRow(rows)
}

type animalScanner interface {
	Scan(dest ...any) error
}

func scanAnimalRow(row animalScanner) (Animal, error) {
	var animal Animal
	err := row.Scan(
		&animal.ID, &animal.FarmID, &animal.AnimalNo, &animal.EarTag, &animal.Name, &animal.Species, &animal.Sex, &animal.Breed, &animal.LifeStage,
		&animal.DOB, &animal.AgeYears, &animal.AgeMonths, &animal.AgeAsOf, &animal.Origin, &animal.ArrivalDate, &animal.DamID, &animal.ShedID, &animal.ShedName,
		&animal.Colour, &animal.Marks, &animal.InitialWeightKg, &animal.MilkEligibility, &animal.Status, &animal.CreatedBy, &animal.CreatedAt, &animal.UpdatedAt, &animal.Version,
	)
	return animal, err
}
