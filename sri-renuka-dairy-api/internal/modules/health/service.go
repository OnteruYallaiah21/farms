package health

import (
	"context"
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

func (s *Service) ListHolds(ctx context.Context, actor middleware.Principal, animalID, status string, params pagination.Params) ([]Hold, pagination.Meta, error) {
	if !middleware.HasPermission(actor, constants.PermissionHealthRead) {
		return nil, pagination.Meta{}, apperrors.ErrPermissionDenied
	}
	filter := ListHoldFilter{Status: strings.ToUpper(strings.TrimSpace(status))}
	if strings.TrimSpace(animalID) != "" {
		parsed, err := uuid.Parse(animalID)
		if err != nil {
			return nil, pagination.Meta{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
				Field: "animal_id", Message: "animal_id is invalid",
			}})
		}
		filter.AnimalID = &parsed
	}
	items, total, err := s.repository.ListHolds(ctx, actor.FarmID, filter, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	if err := s.attachHolds(ctx, items); err != nil {
		return nil, pagination.Meta{}, err
	}
	return items, pagination.NewMeta(params, total), nil
}

func (s *Service) CreateHold(ctx context.Context, actor middleware.Principal, req CreateHoldRequest, requestID string) (Hold, error) {
	if !middleware.HasPermission(actor, constants.PermissionHealthCreate) {
		return Hold{}, apperrors.ErrPermissionDenied
	}
	animalID, err := uuid.Parse(req.AnimalID)
	if err != nil {
		return Hold{}, ErrAnimalNotFound
	}
	kind := strings.ToUpper(strings.TrimSpace(req.RestrictionKind))
	reason := strings.TrimSpace(req.Reason)
	startedAt := time.Now().UTC()
	if strings.TrimSpace(req.StartedAt) != "" {
		parsed, err := time.Parse(time.RFC3339, req.StartedAt)
		if err != nil {
			return Hold{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
				Field: "started_at", Message: "Use an ISO 8601 date-time",
			}})
		}
		startedAt = parsed.UTC()
	}

	var created Hold
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		animal, err := s.repository.GetAnimal(ctx, actor.FarmID, animalID)
		if err != nil {
			return err
		}
		if animal.Status != constants.StatusActive && animal.Status != "REPORTED" {
			return apperrors.Validation("Request validation failed", []apperrors.FieldError{{
				Field: "animal_id", Message: "Health holds apply to active or reported animals",
			}})
		}
		exists, err := s.repository.HasActiveHold(ctx, actor.FarmID, animalID, kind)
		if err != nil {
			return err
		}
		if exists {
			return ErrActiveHoldExists
		}
		hold := Hold{
			ID:              uuid.New(),
			FarmID:          actor.FarmID,
			AnimalID:        animalID,
			AnimalNo:        animal.AnimalNo,
			AnimalName:      animal.Name,
			RestrictionKind: kind,
			Reason:          reason,
			Status:          "ACTIVE",
			StartedAt:       startedAt,
			CreatedBy:       actor.UserID,
			CreatedAt:       time.Now().UTC(),
			Version:         1,
		}
		if err := s.repository.InsertHold(ctx, hold); err != nil {
			return err
		}
		if kind == "MILK" {
			if err := s.repository.SetMilkEligibility(ctx, actor.FarmID, animalID, "HELD", animal.Version); err != nil {
				return err
			}
		}
		holdID := hold.ID
		if err := s.audit.Record(ctx, audit.RecordInput{
			FarmID: &actor.FarmID, UserID: &actor.UserID, Module: "health", Action: "create_hold",
			ResourceType: "health_hold", ResourceID: &holdID, Reason: reason, RequestID: requestID,
			UpdatedValues: map[string]any{
				"animal_id": animalID.String(), "restriction_kind": kind, "reason": reason,
			},
		}); err != nil {
			return err
		}
		created = hold
		return nil
	})
	if err != nil {
		return Hold{}, err
	}
	items := []Hold{created}
	if err := s.attachHolds(ctx, items); err != nil {
		return Hold{}, err
	}
	return items[0], nil
}

func (s *Service) ReleaseHold(ctx context.Context, actor middleware.Principal, holdID uuid.UUID, req ReleaseHoldRequest, requestID string) (Hold, error) {
	if !middleware.HasPermission(actor, constants.PermissionHealthRelease) {
		return Hold{}, apperrors.ErrPermissionDenied
	}
	evidence := strings.TrimSpace(req.Evidence)
	releasedAt := time.Now().UTC()
	if strings.TrimSpace(req.ReleasedAt) != "" {
		parsed, err := time.Parse(time.RFC3339, req.ReleasedAt)
		if err != nil {
			return Hold{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
				Field: "released_at", Message: "Use an ISO 8601 date-time",
			}})
		}
		releasedAt = parsed.UTC()
	}

	var released Hold
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		hold, err := s.repository.GetHold(ctx, actor.FarmID, holdID)
		if err != nil {
			return err
		}
		if hold.Status != "ACTIVE" {
			return ErrHoldNotActive
		}
		if err := s.repository.ReleaseHold(ctx, actor.FarmID, holdID, actor.UserID, releasedAt, evidence, hold.Version); err != nil {
			return err
		}
		if hold.RestrictionKind == "MILK" {
			active, err := s.repository.HasActiveHold(ctx, actor.FarmID, hold.AnimalID, "MILK")
			if err != nil {
				return err
			}
			if !active {
				animal, err := s.repository.GetAnimal(ctx, actor.FarmID, hold.AnimalID)
				if err != nil {
					return err
				}
				if err := s.repository.SetMilkEligibility(ctx, actor.FarmID, hold.AnimalID, "ELIGIBLE", animal.Version); err != nil {
					return err
				}
			}
		}
		if err := s.audit.Record(ctx, audit.RecordInput{
			FarmID: &actor.FarmID, UserID: &actor.UserID, Module: "health", Action: "release_hold",
			ResourceType: "health_hold", ResourceID: &holdID, Reason: evidence, RequestID: requestID,
		}); err != nil {
			return err
		}
		released, err = s.repository.GetHold(ctx, actor.FarmID, holdID)
		return err
	})
	if err != nil {
		return Hold{}, err
	}
	items := []Hold{released}
	if err := s.attachHolds(ctx, items); err != nil {
		return Hold{}, err
	}
	return items[0], nil
}

func (s *Service) ListTreatments(ctx context.Context, actor middleware.Principal, animalID string, params pagination.Params) ([]Treatment, pagination.Meta, error) {
	if !middleware.HasPermission(actor, constants.PermissionTreatmentsRead) {
		return nil, pagination.Meta{}, apperrors.ErrPermissionDenied
	}
	var filterID *uuid.UUID
	if strings.TrimSpace(animalID) != "" {
		parsed, err := uuid.Parse(animalID)
		if err != nil {
			return nil, pagination.Meta{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
				Field: "animal_id", Message: "animal_id is invalid",
			}})
		}
		filterID = &parsed
	}
	items, total, err := s.repository.ListTreatments(ctx, actor.FarmID, filterID, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	if err := s.attachTreatments(ctx, items); err != nil {
		return nil, pagination.Meta{}, err
	}
	return items, pagination.NewMeta(params, total), nil
}

func (s *Service) CreateTreatment(ctx context.Context, actor middleware.Principal, req CreateTreatmentRequest, requestID string) (Treatment, error) {
	if !middleware.HasPermission(actor, constants.PermissionTreatmentsCreate) {
		return Treatment{}, apperrors.ErrPermissionDenied
	}
	animalID, err := uuid.Parse(req.AnimalID)
	if err != nil {
		return Treatment{}, ErrAnimalNotFound
	}
	dose, err := parseDose(req.Dose)
	if err != nil {
		return Treatment{}, err
	}
	administeredAt := time.Now().UTC()
	if strings.TrimSpace(req.AdministeredAt) != "" {
		parsed, err := time.Parse(time.RFC3339, req.AdministeredAt)
		if err != nil {
			return Treatment{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
				Field: "administered_at", Message: "Use an ISO 8601 date-time",
			}})
		}
		administeredAt = parsed.UTC()
	}
	var withdrawalUntil *time.Time
	if strings.TrimSpace(req.WithdrawalUntil) != "" {
		parsed, err := time.Parse(time.RFC3339, req.WithdrawalUntil)
		if err != nil {
			return Treatment{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
				Field: "withdrawal_until", Message: "Use an ISO 8601 date-time",
			}})
		}
		parsed = parsed.UTC()
		if !parsed.After(administeredAt) {
			return Treatment{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
				Field: "withdrawal_until", Message: "Withdrawal end must be after administration time",
			}})
		}
		withdrawalUntil = &parsed
	}
	medicine := strings.TrimSpace(req.Medicine)
	unit := strings.TrimSpace(req.Unit)
	var notes *string
	if trimmed := strings.TrimSpace(req.Notes); trimmed != "" {
		notes = &trimmed
	}

	animal, err := s.repository.GetAnimal(ctx, actor.FarmID, animalID)
	if err != nil {
		return Treatment{}, err
	}
	if animal.Status != constants.StatusActive && animal.Status != "REPORTED" {
		return Treatment{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field: "animal_id", Message: "Treatments apply to active or reported animals",
		}})
	}

	item := Treatment{
		ID:              uuid.New(),
		FarmID:          actor.FarmID,
		AnimalID:        animalID,
		AnimalNo:        animal.AnimalNo,
		AnimalName:      animal.Name,
		Medicine:        medicine,
		Dose:            dose,
		Unit:            unit,
		AdministeredAt:  administeredAt,
		WithdrawalUntil: withdrawalUntil,
		Notes:           notes,
		RecordedBy:      actor.UserID,
		CreatedAt:       time.Now().UTC(),
		Version:         1,
	}
	if err := s.repository.InsertTreatment(ctx, item); err != nil {
		return Treatment{}, err
	}
	treatmentID := item.ID
	if err := s.audit.Record(ctx, audit.RecordInput{
		FarmID: &actor.FarmID, UserID: &actor.UserID, Module: "health", Action: "create_treatment",
		ResourceType: "treatment", ResourceID: &treatmentID, RequestID: requestID,
		UpdatedValues: map[string]any{
			"animal_id": animalID.String(), "medicine": medicine, "dose": item.Dose, "unit": unit,
		},
	}); err != nil {
		return Treatment{}, err
	}
	items := []Treatment{item}
	if err := s.attachTreatments(ctx, items); err != nil {
		return Treatment{}, err
	}
	return items[0], nil
}

func actorName(info *actors.Info) string {
	if info == nil {
		return ""
	}
	if name := strings.TrimSpace(info.DisplayName); name != "" {
		return name
	}
	return info.Username
}

func (s *Service) attachHolds(ctx context.Context, items []Hold) error {
	ids := make([]uuid.UUID, 0, len(items)*2)
	for _, item := range items {
		ids = append(ids, item.CreatedBy)
		if item.ReleasedBy != nil {
			ids = append(ids, *item.ReleasedBy)
		}
	}
	found, err := s.actors.Load(ctx, ids)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].CreatedByName = actorName(actors.Lookup(found, items[i].CreatedBy))
		if items[i].ReleasedBy != nil {
			name := actorName(actors.Lookup(found, *items[i].ReleasedBy))
			items[i].ReleasedByName = &name
		}
	}
	return nil
}

func (s *Service) attachTreatments(ctx context.Context, items []Treatment) error {
	ids := make([]uuid.UUID, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.RecordedBy)
	}
	found, err := s.actors.Load(ctx, ids)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].RecordedByName = actorName(actors.Lookup(found, items[i].RecordedBy))
	}
	return nil
}
