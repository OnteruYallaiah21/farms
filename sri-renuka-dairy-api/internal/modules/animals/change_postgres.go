package animals

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"sri-renuka-dairy-api/internal/platform/database"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
	"sri-renuka-dairy-api/internal/shared/pagination"
)

func (r *PostgresRepository) UpdateAnimal(ctx context.Context, animal Animal, updatedBy uuid.UUID, expectedVersion int) error {
	tag, err := database.Conn(ctx, r.pool).Exec(ctx, `
		UPDATE animals
		SET animal_no = $1,
		    ear_tag = $2,
		    name = $3,
		    species = $4,
		    sex = $5,
		    breed = $6,
		    life_stage = $7,
		    dob = $8,
		    age_years = $9,
		    age_months = $10,
		    arrival_date = $11,
		    shed_id = $12,
		    colour = $13,
		    marks = $14,
		    initial_weight_kg = $15,
		    milk_eligibility = $16,
		    dam_id = $17,
		    updated_by = $18,
		    updated_at = NOW(),
		    version = version + 1
		WHERE id = $19 AND farm_id = $20 AND version = $21
	`, animal.AnimalNo, animal.EarTag, animal.Name, animal.Species, animal.Sex, animal.Breed, animal.LifeStage,
		animal.DOB, animal.AgeYears, animal.AgeMonths, animal.ArrivalDate, animal.ShedID, animal.Colour, animal.Marks,
		animal.InitialWeightKg, animal.MilkEligibility, animal.DamID, updatedBy, animal.ID, animal.FarmID, expectedVersion)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrAnimalExists
		}
		return fmt.Errorf("update animal: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.ErrConflict
	}
	return nil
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
		return fmt.Errorf("update animal status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.ErrConflict
	}
	return nil
}

func (r *PostgresRepository) CreateChangeRequest(ctx context.Context, item ChangeRequest) error {
	current, err := json.Marshal(item.CurrentSnapshot)
	if err != nil {
		return err
	}
	proposed, err := json.Marshal(item.ProposedValue)
	if err != nil {
		return err
	}
	_, err = database.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO animal_change_requests (
			id, farm_id, animal_id, requested_by, kind, reason, current_snapshot, proposed_value,
			animal_version, status, created_at, version
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
	`, item.ID, item.FarmID, item.AnimalID, item.RequestedBy, item.Kind, item.Reason, current, proposed,
		item.AnimalVersion, item.Status, item.CreatedAt, item.Version)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrChangeRequestPending
		}
		return fmt.Errorf("insert animal change request: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetChangeRequest(ctx context.Context, farmID, requestID uuid.UUID) (ChangeRequest, error) {
	item, err := scanChangeRequest(database.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT c.id, c.farm_id, c.animal_id, a.animal_no, c.requested_by, c.kind, c.reason, c.current_snapshot, c.proposed_value,
		       c.animal_version, c.status, c.decided_by, c.decision_comment, c.decided_at, c.created_at, c.version
		FROM animal_change_requests c
		INNER JOIN animals a ON a.id = c.animal_id AND a.farm_id = c.farm_id
		WHERE c.farm_id = $1 AND c.id = $2
	`, farmID, requestID))
	if errors.Is(err, pgx.ErrNoRows) {
		return ChangeRequest{}, ErrAnimalNotFound
	}
	return item, err
}

func (r *PostgresRepository) ListChangeRequests(ctx context.Context, farmID uuid.UUID, status string, requestedBy *uuid.UUID, params pagination.Params) ([]ChangeRequest, int, error) {
	where := "c.farm_id = $1"
	args := []any{farmID}
	next := 2
	if status != "" {
		where += fmt.Sprintf(" AND c.status = $%d", next)
		args = append(args, status)
		next++
	}
	if requestedBy != nil {
		where += fmt.Sprintf(" AND c.requested_by = $%d", next)
		args = append(args, *requestedBy)
		next++
	}
	var total int
	if err := database.Conn(ctx, r.pool).QueryRow(ctx, `SELECT COUNT(*) FROM animal_change_requests c WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count animal change requests: %w", err)
	}
	args = append(args, params.PageSize, params.Offset)
	rows, err := database.Conn(ctx, r.pool).Query(ctx, fmt.Sprintf(`
		SELECT c.id, c.farm_id, c.animal_id, a.animal_no, c.requested_by, c.kind, c.reason, c.current_snapshot, c.proposed_value,
		       c.animal_version, c.status, c.decided_by, c.decision_comment, c.decided_at, c.created_at, c.version
		FROM animal_change_requests c
		INNER JOIN animals a ON a.id = c.animal_id AND a.farm_id = c.farm_id
		WHERE %s
		ORDER BY c.created_at DESC
		LIMIT $%d OFFSET $%d
	`, where, next, next+1), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list animal change requests: %w", err)
	}
	defer rows.Close()
	items := make([]ChangeRequest, 0)
	for rows.Next() {
		item, err := scanChangeRequest(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (r *PostgresRepository) SaveChangeDecision(ctx context.Context, item ChangeRequest) error {
	tag, err := database.Conn(ctx, r.pool).Exec(ctx, `
		UPDATE animal_change_requests
		SET status = $1,
		    decided_by = $2,
		    decision_comment = $3,
		    decided_at = $4,
		    version = version + 1
		WHERE id = $5 AND farm_id = $6 AND status = 'PENDING' AND version = $7
	`, item.Status, item.DecidedBy, item.DecisionComment, item.DecidedAt, item.ID, item.FarmID, item.Version)
	if err != nil {
		return fmt.Errorf("save animal change decision: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrChangeRequestClosed
	}
	return nil
}

type changeScanner interface {
	Scan(dest ...any) error
}

func scanChangeRequest(row changeScanner) (ChangeRequest, error) {
	var item ChangeRequest
	var current []byte
	var proposed []byte
	err := row.Scan(
		&item.ID, &item.FarmID, &item.AnimalID, &item.AnimalNo, &item.RequestedBy, &item.Kind, &item.Reason, &current, &proposed,
		&item.AnimalVersion, &item.Status, &item.DecidedBy, &item.DecisionComment, &item.DecidedAt, &item.CreatedAt, &item.Version,
	)
	if err != nil {
		return ChangeRequest{}, err
	}
	if err := json.Unmarshal(current, &item.CurrentSnapshot); err != nil {
		return ChangeRequest{}, err
	}
	if err := json.Unmarshal(proposed, &item.ProposedValue); err != nil {
		return ChangeRequest{}, err
	}
	return item, nil
}
