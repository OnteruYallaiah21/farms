package milk

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/modules/audit"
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
				Field:   "animal_id",
				Message: "animal_id is invalid",
			}})
		}
		filter.AnimalID = &parsed
	}
	if filter.FarmDate != "" {
		if _, err := ParseDate(filter.FarmDate); err != nil {
			return nil, pagination.Meta{}, err
		}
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

func (s *Service) Start(ctx context.Context, actor middleware.Principal, req StartEntryRequest, requestID string) (Entry, error) {
	animal, session, err := s.readyAnimal(ctx, actor, req.AnimalID, req.Session)
	if err != nil {
		return Entry{}, err
	}
	farmDate := FarmToday()
	existing, err := s.repository.GetSession(ctx, actor.FarmID, animal.ID, farmDate, session)
	if err == nil {
		if existing.Status == "SUBMITTED" {
			if sameFarmDate(existing.FarmDate, farmDate) {
				return existing, nil
			}
			return Entry{}, apperrors.New(409, "CONFLICT", "This animal already has a submitted milk record for that session", apperrors.ErrConflict)
		}
		return Entry{}, apperrors.New(409, "CONFLICT", "Milking already started for this animal session", apperrors.ErrConflict)
	}
	if !errors.Is(err, ErrEntryNotFound) {
		return Entry{}, err
	}
	now := time.Now().UTC()
	entry := Entry{
		ID:               uuid.New(),
		FarmID:           actor.FarmID,
		AnimalID:         animal.ID,
		AnimalNo:         animal.AnimalNo,
		AnimalName:       animal.Name,
		Species:          animal.Species,
		FarmDate:         farmDate,
		Session:          session,
		Status:           "STARTED",
		StartedBy:        actor.UserID,
		MilkingStartedAt: now,
		CreatedAt:        now,
		Version:          1,
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repository.Create(ctx, entry); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "milk",
			Action:       "start_milking",
			ResourceType: "milk_entry",
			ResourceID:   &entry.ID,
			UpdatedValues: map[string]any{
				"animal_no":          entry.AnimalNo,
				"farm_date":          entry.FarmDate.Format("2006-01-02"),
				"session":            entry.Session,
				"milking_started_at": entry.MilkingStartedAt,
				"status":             entry.Status,
			},
			RequestID: requestID,
		})
	})
	if err != nil {
		return Entry{}, err
	}
	return s.withActors(ctx, actor.FarmID, entry.ID)
}

func (s *Service) Create(ctx context.Context, actor middleware.Principal, req CreateEntryRequest, requestID string) (Entry, error) {
	animal, session, err := s.readyAnimal(ctx, actor, req.AnimalID, req.Session)
	if err != nil {
		return Entry{}, err
	}
	quantity, err := ParseQuantity("quantity_litres", req.QuantityLitres)
	if err != nil {
		return Entry{}, err
	}
	fat, err := ParseFat(req.FatPercent)
	if err != nil {
		return Entry{}, err
	}
	temperature, err := ParseTemperatureC(req.TemperatureC)
	if err != nil {
		return Entry{}, err
	}
	farmDate := FarmToday()
	now := time.Now().UTC()
	existing, err := s.repository.GetSession(ctx, actor.FarmID, animal.ID, farmDate, session)
	if err != nil && !errors.Is(err, ErrEntryNotFound) {
		return Entry{}, err
	}
	if err == nil && existing.Status == "SUBMITTED" {
		if !sameFarmDate(existing.FarmDate, farmDate) {
			return Entry{}, apperrors.New(409, "CONFLICT", "This milk record is locked because it is not for today", apperrors.ErrConflict)
		}
		existing.QuantityLitres = &quantity
		existing.FatPercent = &fat
		existing.TemperatureC = &temperature
		err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
			if err := s.repository.UpdateSubmittedToday(ctx, existing); err != nil {
				return err
			}
			return s.audit.Record(ctx, audit.RecordInput{
				FarmID:       &actor.FarmID,
				UserID:       &actor.UserID,
				Module:       "milk",
				Action:       "update_milk_entry",
				ResourceType: "milk_entry",
				ResourceID:   &existing.ID,
				UpdatedValues: map[string]any{
					"animal_no":       existing.AnimalNo,
					"farm_date":       farmDate.Format("2006-01-02"),
					"session":         session,
					"quantity_litres": quantity,
					"fat_percent":     fat,
					"temperature_c":   temperature,
				},
				RequestID: requestID,
			})
		})
		if err != nil {
			return Entry{}, err
		}
		return s.withActors(ctx, actor.FarmID, existing.ID)
	}

	entry := existing
	if errors.Is(err, ErrEntryNotFound) {
		entry = Entry{
			ID:               uuid.New(),
			FarmID:           actor.FarmID,
			AnimalID:         animal.ID,
			AnimalNo:         animal.AnimalNo,
			AnimalName:       animal.Name,
			Species:          animal.Species,
			FarmDate:         farmDate,
			Session:          session,
			Status:           "SUBMITTED",
			StartedBy:        actor.UserID,
			MilkingStartedAt: now,
			CollectedAt:      &now,
			SubmittedBy:      &actor.UserID,
			SubmittedAt:      &now,
			CreatedAt:        now,
			Version:          1,
			QuantityLitres:   &quantity,
			FatPercent:       &fat,
			TemperatureC:     &temperature,
		}
	} else {
		entry.QuantityLitres = &quantity
		entry.FatPercent = &fat
		entry.TemperatureC = &temperature
		entry.Status = "SUBMITTED"
		entry.CollectedAt = &now
		entry.SubmittedBy = &actor.UserID
		entry.SubmittedAt = &now
	}

	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if existing.ID == uuid.Nil {
			if err := s.repository.Create(ctx, entry); err != nil {
				return err
			}
		} else if err := s.repository.Complete(ctx, entry); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "milk",
			Action:       "submit_milk_entry",
			ResourceType: "milk_entry",
			ResourceID:   &entry.ID,
			UpdatedValues: map[string]any{
				"animal_no":          entry.AnimalNo,
				"farm_date":          entry.FarmDate.Format("2006-01-02"),
				"session":            entry.Session,
				"quantity_litres":    quantity,
				"fat_percent":        fat,
				"temperature_c":      temperature,
				"milking_started_at": entry.MilkingStartedAt,
				"collected_at":       now,
				"status":             entry.Status,
			},
			RequestID: requestID,
		})
	})
	if err != nil {
		return Entry{}, err
	}
	return s.withActors(ctx, actor.FarmID, entry.ID)
}

func (s *Service) withActors(ctx context.Context, farmID, entryID uuid.UUID) (Entry, error) {
	entry, err := s.repository.Get(ctx, farmID, entryID)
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
	ids := make([]uuid.UUID, 0, len(entries)*2)
	for _, entry := range entries {
		ids = append(ids, entry.StartedBy)
		if entry.SubmittedBy != nil {
			ids = append(ids, *entry.SubmittedBy)
		}
	}
	found, err := s.actors.Load(ctx, ids)
	if err != nil {
		return err
	}
	for i := range entries {
		entries[i].StartedByUser = actors.Lookup(found, entries[i].StartedBy)
		entries[i].SubmittedByUser = actors.LookupPtr(found, entries[i].SubmittedBy)
	}
	return nil
}

func (s *Service) readyAnimal(ctx context.Context, actor middleware.Principal, animalIDValue, sessionValue string) (AnimalRef, string, error) {
	if actor.Role != constants.RoleOperator && actor.Role != constants.RoleWorker {
		return AnimalRef{}, "", apperrors.ErrPermissionDenied
	}
	animalID, err := uuid.Parse(animalIDValue)
	if err != nil {
		return AnimalRef{}, "", ErrAnimalNotFound
	}
	animal, err := s.repository.GetAnimal(ctx, actor.FarmID, animalID)
	if err != nil {
		return AnimalRef{}, "", err
	}
	if animal.Status != constants.StatusActive {
		return AnimalRef{}, "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "animal_id",
			Message: "milk cannot be entered because this buffalo is not active",
		}})
	}
	if animal.Sex != "FEMALE" {
		return AnimalRef{}, "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "animal_id",
			Message: "milk can be recorded only for a female animal",
		}})
	}
	session, err := NormalizeSession(sessionValue)
	if err != nil {
		return AnimalRef{}, "", err
	}
	return animal, session, nil
}
