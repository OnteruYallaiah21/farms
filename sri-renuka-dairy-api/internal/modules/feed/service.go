package feed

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

func (s *Service) Create(ctx context.Context, actor middleware.Principal, req CreateEntryRequest, requestID string) (Entry, error) {
	if actor.Role != constants.RoleOperator && actor.Role != constants.RoleWorker {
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
			Field:   "animal_id",
			Message: "feed cannot be entered because this animal is not active",
		}})
	}
	session, err := NormalizeSession(req.Session)
	if err != nil {
		return Entry{}, err
	}
	feedType, err := NormalizeFeedType(req.FeedType)
	if err != nil {
		return Entry{}, err
	}
	quantity, err := ParseQuantity("quantity_kg", req.QuantityKg)
	if err != nil {
		return Entry{}, err
	}
	var leftover *string
	if strings.TrimSpace(req.LeftoverKg) != "" {
		parsed, err := ParseQuantity("leftover_kg", req.LeftoverKg)
		if err != nil {
			return Entry{}, err
		}
		leftover = &parsed
	}
	feedName := strings.TrimSpace(req.FeedName)
	if feedType == "OTHER" && len(feedName) < 2 {
		return Entry{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "feed_name",
			Message: "feed_name is required when feed_type is OTHER",
		}})
	}
	if feedName == "" {
		feedName = DefaultFeedName(feedType)
	}
	var notes *string
	if trimmed := strings.TrimSpace(req.Notes); trimmed != "" {
		notes = &trimmed
	}
	farmDate := FarmToday()
	existing, err := s.repository.GetSession(ctx, actor.FarmID, animal.ID, farmDate, session, feedType)
	if err == nil {
		if !sameFarmDate(existing.FarmDate, farmDate) {
			return Entry{}, apperrors.New(409, "CONFLICT", "This feed record is locked because it is not for today", apperrors.ErrConflict)
		}
		existing.QuantityKg = quantity
		existing.LeftoverKg = leftover
		existing.Notes = notes
		existing.FeedName = feedName
		err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
			if err := s.repository.UpdateSubmittedToday(ctx, existing); err != nil {
				return err
			}
			return s.audit.Record(ctx, audit.RecordInput{
				FarmID:       &actor.FarmID,
				UserID:       &actor.UserID,
				Module:       "feed",
				Action:       "update_feed_entry",
				ResourceType: "feed_entry",
				ResourceID:   &existing.ID,
				UpdatedValues: map[string]any{
					"animal_no":   existing.AnimalNo,
					"farm_date":   farmDate.Format("2006-01-02"),
					"session":     session,
					"feed_type":   feedType,
					"quantity_kg": quantity,
				},
				RequestID: requestID,
			})
		})
		if err != nil {
			return Entry{}, err
		}
		entry, err := s.repository.Get(ctx, actor.FarmID, existing.ID)
		if err != nil {
			return Entry{}, err
		}
		items := []Entry{entry}
		if err := s.attach(ctx, items); err != nil {
			return Entry{}, err
		}
		return items[0], nil
	}
	if err != nil && !errors.Is(err, ErrEntryNotFound) {
		return Entry{}, err
	}

	now := time.Now().UTC()
	entry := Entry{
		ID:          uuid.New(),
		FarmID:      actor.FarmID,
		AnimalID:    animal.ID,
		AnimalNo:    animal.AnimalNo,
		AnimalName:  animal.Name,
		Species:     animal.Species,
		FarmDate:    FarmToday(),
		Session:     session,
		FeedType:    feedType,
		FeedName:    feedName,
		QuantityKg:  quantity,
		LeftoverKg:  leftover,
		Notes:       notes,
		Status:      "SUBMITTED",
		SubmittedBy: actor.UserID,
		FedAt:       now,
		SubmittedAt: now,
		CreatedAt:   now,
		Version:     1,
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repository.Create(ctx, entry); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "feed",
			Action:       "submit_feed_entry",
			ResourceType: "feed_entry",
			ResourceID:   &entry.ID,
			UpdatedValues: map[string]any{
				"animal_no":   entry.AnimalNo,
				"farm_date":   entry.FarmDate.Format("2006-01-02"),
				"session":     entry.Session,
				"feed_type":   entry.FeedType,
				"feed_name":   entry.FeedName,
				"quantity_kg": entry.QuantityKg,
				"fed_at":      entry.FedAt,
				"status":      entry.Status,
			},
			RequestID: requestID,
		})
	})
	if err != nil {
		return Entry{}, err
	}
	entry, err = s.repository.Get(ctx, actor.FarmID, entry.ID)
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
	for _, entry := range entries {
		ids = append(ids, entry.SubmittedBy)
	}
	found, err := s.actors.Load(ctx, ids)
	if err != nil {
		return err
	}
	for i := range entries {
		entries[i].SubmittedByUser = actors.Lookup(found, entries[i].SubmittedBy)
	}
	return nil
}
