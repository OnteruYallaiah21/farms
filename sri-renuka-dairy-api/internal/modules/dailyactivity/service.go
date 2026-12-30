package dailyactivity

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/modules/milk"
	"sri-renuka-dairy-api/internal/shared/actors"
	"sri-renuka-dairy-api/internal/shared/constants"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
	"sri-renuka-dairy-api/internal/shared/pagination"
)

type TransactionRunner interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type Service struct {
	repository *PostgresRepository
	audit      *audit.Service
	tx         TransactionRunner
	actors     *actors.Directory
}

func NewService(repository *PostgresRepository, auditService *audit.Service, tx TransactionRunner, directory *actors.Directory) *Service {
	return &Service{repository: repository, audit: auditService, tx: tx, actors: directory}
}

func (s *Service) List(ctx context.Context, actor middleware.Principal, animalID, farmDate string, params pagination.Params) ([]Entry, pagination.Meta, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator && actor.Role != constants.RoleWorker {
		return nil, pagination.Meta{}, apperrors.ErrPermissionDenied
	}
	filter := ListFilter{FarmDate: strings.TrimSpace(farmDate)}
	if strings.TrimSpace(animalID) != "" {
		parsed, err := uuid.Parse(animalID)
		if err != nil {
			return nil, pagination.Meta{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
				Field: "animal_id", Message: "animal_id is invalid",
			}})
		}
		filter.AnimalID = &parsed
	}
	entries, total, err := s.repository.List(ctx, actor.FarmID, filter, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	if err := s.attach(ctx, entries); err != nil {
		return nil, pagination.Meta{}, err
	}
	return entries, pagination.NewMeta(params, total), nil
}

func (s *Service) Create(ctx context.Context, actor middleware.Principal, req CreateEntryRequest, requestID string) (Entry, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator && actor.Role != constants.RoleWorker {
		return Entry{}, apperrors.ErrPermissionDenied
	}
	animalID, err := uuid.Parse(req.AnimalID)
	if err != nil {
		return Entry{}, ErrAnimalNotFound
	}
	animal, err := s.repository.GetAnimal(ctx, actor.FarmID, animalID)
	if err != nil {
		return Entry{}, err
	}
	if animal.Status != constants.StatusActive {
		return Entry{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field: "animal_id", Message: "daily activity cannot be entered because this animal is not active",
		}})
	}
	session, err := NormalizeSession(req.Session)
	if err != nil {
		return Entry{}, err
	}
	milkQty, err := optionalDecimal("milk_quantity_litres", req.MilkQuantityLitres)
	if err != nil {
		return Entry{}, err
	}
	fat, err := optionalDecimal("fat_percent", req.FatPercent)
	if err != nil {
		return Entry{}, err
	}
	temp, err := optionalDecimal("temperature_c", req.TemperatureC)
	if err != nil {
		return Entry{}, err
	}
	weight, err := optionalDecimal("weight_kg", req.WeightKg)
	if err != nil {
		return Entry{}, err
	}
	if req.AbnormalObserved && len(strings.TrimSpace(req.AbnormalNotes)) < 3 {
		return Entry{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field: "abnormal_notes", Message: "Describe the abnormal observation when abnormal_observed is true",
		}})
	}
	var abnormalNotes *string
	if trimmed := strings.TrimSpace(req.AbnormalNotes); trimmed != "" {
		abnormalNotes = &trimmed
	}
	var remarks *string
	if trimmed := strings.TrimSpace(req.Remarks); trimmed != "" {
		remarks = &trimmed
	}
	now := time.Now().UTC()
	farmDate := milk.FarmToday()
	entry := Entry{
		ID:                 uuid.New(),
		FarmID:             actor.FarmID,
		AnimalID:           animal.ID,
		AnimalNo:           animal.AnimalNo,
		AnimalName:         animal.Name,
		FarmDate:           farmDate,
		Session:            session,
		MilkQuantityLitres: milkQty,
		FatPercent:         fat,
		TemperatureC:       temp,
		WeightKg:           weight,
		FeedIntake:         strings.ToUpper(strings.TrimSpace(req.FeedIntake)),
		WaterIntake:        strings.ToUpper(strings.TrimSpace(req.WaterIntake)),
		Behaviour:          strings.ToUpper(strings.TrimSpace(req.Behaviour)),
		AbnormalObserved:   req.AbnormalObserved,
		AbnormalNotes:      abnormalNotes,
		Remarks:            remarks,
		Status:             "SUBMITTED",
		RecordedBy:         actor.UserID,
		RecordedAt:         now,
		CreatedAt:          now,
		Version:            1,
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repository.Create(ctx, entry); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "daily_activity",
			Action:       "submit_daily_activity",
			ResourceType: "daily_activity",
			ResourceID:   &entry.ID,
			UpdatedValues: map[string]any{
				"animal_id":         entry.AnimalID.String(),
				"session":           entry.Session,
				"abnormal_observed": entry.AbnormalObserved,
			},
			RequestID: requestID,
		})
	})
	if err != nil {
		return Entry{}, err
	}
	items := []Entry{entry}
	if err := s.attach(ctx, items); err != nil {
		return Entry{}, err
	}
	return items[0], nil
}

func (s *Service) attach(ctx context.Context, entries []Entry) error {
	ids := make([]uuid.UUID, 0, len(entries))
	for _, item := range entries {
		ids = append(ids, item.RecordedBy)
	}
	found, err := s.actors.Load(ctx, ids)
	if err != nil {
		return err
	}
	for i := range entries {
		entries[i].RecordedByUser = actors.Lookup(found, entries[i].RecordedBy)
	}
	return nil
}
