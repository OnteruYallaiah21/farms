package animals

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

func (s *Service) ListChangeRequests(ctx context.Context, actor middleware.Principal, status string, params pagination.Params) ([]ChangeRequest, pagination.Meta, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator {
		return nil, pagination.Meta{}, apperrors.ErrPermissionDenied
	}
	var requestedBy *uuid.UUID
	if actor.Role == constants.RoleOperator {
		requestedBy = &actor.UserID
	}
	items, total, err := s.repository.ListChangeRequests(ctx, actor.FarmID, strings.ToUpper(strings.TrimSpace(status)), requestedBy, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	if err := s.attachChangeRequests(ctx, items); err != nil {
		return nil, pagination.Meta{}, err
	}
	return items, pagination.NewMeta(params, total), nil
}

func (s *Service) GetChangeRequest(ctx context.Context, actor middleware.Principal, requestID uuid.UUID) (ChangeRequest, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator {
		return ChangeRequest{}, apperrors.ErrPermissionDenied
	}
	item, err := s.repository.GetChangeRequest(ctx, actor.FarmID, requestID)
	if err != nil {
		return ChangeRequest{}, err
	}
	if actor.Role == constants.RoleOperator && item.RequestedBy != actor.UserID {
		return ChangeRequest{}, apperrors.ErrPermissionDenied
	}
	items := []ChangeRequest{item}
	if err := s.attachChangeRequests(ctx, items); err != nil {
		return ChangeRequest{}, err
	}
	return items[0], nil
}

func (s *Service) CreateChangeRequest(ctx context.Context, actor middleware.Principal, req CreateChangeRequest, requestID string) (ChangeRequest, error) {
	if actor.Role != constants.RoleOperator {
		return ChangeRequest{}, apperrors.ErrPermissionDenied
	}
	animalID, err := uuid.Parse(req.AnimalID)
	if err != nil {
		return ChangeRequest{}, ErrAnimalNotFound
	}
	animal, err := s.repository.GetAnimal(ctx, actor.FarmID, animalID)
	if err != nil {
		return ChangeRequest{}, err
	}
	proposed, err := normalizeProposed(req.ProposedValue)
	if err != nil {
		return ChangeRequest{}, err
	}
	if proposed.AnimalNo != animal.AnimalNo {
		return ChangeRequest{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "animal_no",
			Message: "Animal number is permanent and cannot be changed",
		}})
	}
	if _, err := s.applyProposed(ctx, actor.FarmID, animal, proposed); err != nil {
		return ChangeRequest{}, err
	}
	item := ChangeRequest{
		ID:              uuid.New(),
		FarmID:          actor.FarmID,
		AnimalID:        animal.ID,
		AnimalNo:        animal.AnimalNo,
		RequestedBy:     actor.UserID,
		Kind:            "CORRECTION",
		Reason:          strings.TrimSpace(req.Reason),
		CurrentSnapshot: ToAnimalResponse(animal),
		ProposedValue:   proposed,
		AnimalVersion:   animal.Version,
		Status:          "PENDING",
		CreatedAt:       time.Now().UTC(),
		Version:         1,
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repository.CreateChangeRequest(ctx, item); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "animals",
			Action:       "request_animal_correction",
			ResourceType: "animal_change_request",
			ResourceID:   &item.ID,
			UpdatedValues: map[string]any{
				"animal_id": animal.ID.String(),
				"reason":    item.Reason,
			},
			Reason:    item.Reason,
			RequestID: requestID,
		})
	})
	if err != nil {
		return ChangeRequest{}, err
	}
	return s.GetChangeRequest(ctx, actor, item.ID)
}

func (s *Service) DecideChangeRequest(ctx context.Context, actor middleware.Principal, requestID uuid.UUID, req ChangeDecisionRequest, requestIDHeader string) (ChangeRequest, error) {
	if actor.Role != constants.RoleAdmin {
		return ChangeRequest{}, apperrors.ErrPermissionDenied
	}
	item, err := s.repository.GetChangeRequest(ctx, actor.FarmID, requestID)
	if err != nil {
		return ChangeRequest{}, err
	}
	if item.Version != req.ExpectedVersion {
		return ChangeRequest{}, apperrors.ErrConflict
	}
	if item.Status != "PENDING" {
		return ChangeRequest{}, ErrChangeRequestClosed
	}
	outcome := "REJECTED"
	if strings.EqualFold(req.Decision, "approve") || strings.EqualFold(req.Decision, "APPROVED") {
		outcome = "APPROVED"
	}
	now := time.Now().UTC()
	comment := strings.TrimSpace(req.Comment)
	item.Status = outcome
	item.DecidedBy = &actor.UserID
	item.DecisionComment = &comment
	item.DecidedAt = &now

	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if outcome == "APPROVED" {
			animal, err := s.repository.GetAnimal(ctx, actor.FarmID, item.AnimalID)
			if err != nil {
				return err
			}
			updated, err := s.applyProposed(ctx, actor.FarmID, animal, item.ProposedValue)
			if err != nil {
				return err
			}
			if err := s.repository.UpdateAnimal(ctx, updated, actor.UserID, item.AnimalVersion); err != nil {
				return err
			}
		}
		if err := s.repository.SaveChangeDecision(ctx, item); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "animals",
			Action:       "decide_animal_correction",
			ResourceType: "animal_change_request",
			ResourceID:   &item.ID,
			UpdatedValues: map[string]any{
				"status":  outcome,
				"comment": comment,
			},
			Reason:    comment,
			RequestID: requestIDHeader,
		})
	})
	if err != nil {
		return ChangeRequest{}, err
	}
	return s.GetChangeRequest(ctx, actor, requestID)
}

func (s *Service) attachChangeRequests(ctx context.Context, items []ChangeRequest) error {
	ids := make([]uuid.UUID, 0, len(items)*2)
	for _, item := range items {
		ids = append(ids, item.RequestedBy)
		if item.DecidedBy != nil {
			ids = append(ids, *item.DecidedBy)
		}
	}
	found, err := s.actors.Load(ctx, ids)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].RequestedByUser = actors.Lookup(found, items[i].RequestedBy)
		items[i].DecidedByUser = actors.LookupPtr(found, items[i].DecidedBy)
	}
	return nil
}

func normalizeProposed(value ProposedAnimalDetails) (ProposedAnimalDetails, error) {
	value.AnimalNo = strings.ToUpper(strings.TrimSpace(value.AnimalNo))
	value.EarTag = strings.TrimSpace(value.EarTag)
	value.Name = strings.TrimSpace(value.Name)
	value.Species = strings.ToUpper(strings.TrimSpace(value.Species))
	value.Sex = strings.ToUpper(strings.TrimSpace(value.Sex))
	value.Breed = strings.TrimSpace(value.Breed)
	value.LifeStage = strings.ToUpper(strings.TrimSpace(value.LifeStage))
	value.DOB = strings.TrimSpace(value.DOB)
	value.ArrivalDate = strings.TrimSpace(value.ArrivalDate)
	value.ShedID = strings.TrimSpace(value.ShedID)
	value.Colour = strings.TrimSpace(value.Colour)
	value.Marks = strings.TrimSpace(value.Marks)
	value.InitialWeightKg = strings.TrimSpace(value.InitialWeightKg)
	value.MilkEligibility = strings.ToUpper(strings.TrimSpace(value.MilkEligibility))
	if value.AnimalNo == "" || value.Species == "" || value.Sex == "" || value.LifeStage == "" || value.ArrivalDate == "" || value.ShedID == "" {
		return ProposedAnimalDetails{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "proposed_value",
			Message: "animal_no, species, sex, life_stage, arrival_date, and shed_id are required",
		}})
	}
	if value.Species != "BUFFALO" && value.Species != "CATTLE" {
		return ProposedAnimalDetails{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{Field: "species", Message: "species is invalid"}})
	}
	if value.Sex != "FEMALE" && value.Sex != "MALE" {
		return ProposedAnimalDetails{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{Field: "sex", Message: "sex is invalid"}})
	}
	if value.LifeStage != "CALF" && value.LifeStage != "GROWING" && value.LifeStage != "ADULT" {
		return ProposedAnimalDetails{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{Field: "life_stage", Message: "life_stage is invalid"}})
	}
	if value.MilkEligibility == "" {
		value.MilkEligibility = "PENDING"
	}
	if value.MilkEligibility != "PENDING" && value.MilkEligibility != "ELIGIBLE" && value.MilkEligibility != "HELD" {
		return ProposedAnimalDetails{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{Field: "milk_eligibility", Message: "milk_eligibility is invalid"}})
	}
	return value, nil
}

func (s *Service) applyProposed(ctx context.Context, farmID uuid.UUID, animal Animal, proposed ProposedAnimalDetails) (Animal, error) {
	shedID, err := uuid.Parse(proposed.ShedID)
	if err != nil {
		return Animal{}, ErrShedNotFound
	}
	shed, err := s.repository.GetShed(ctx, farmID, shedID)
	if err != nil {
		return Animal{}, err
	}
	arrival, err := parseDate(proposed.ArrivalDate)
	if err != nil {
		return Animal{}, err
	}
	dob, err := parseOptionalDate(proposed.DOB)
	if err != nil {
		return Animal{}, err
	}
	weight, err := parseOptionalWeight(proposed.InitialWeightKg)
	if err != nil {
		return Animal{}, err
	}
	animal.EarTag = optionalString(proposed.EarTag)
	animal.Name = optionalString(proposed.Name)
	animal.Species = proposed.Species
	animal.Sex = proposed.Sex
	animal.Breed = optionalString(proposed.Breed)
	animal.LifeStage = proposed.LifeStage
	animal.DOB = dob
	if proposed.AgeYears != nil || proposed.AgeMonths != nil {
		animal.AgeYears = proposed.AgeYears
		animal.AgeMonths = proposed.AgeMonths
	}
	animal.ArrivalDate = arrival
	animal.ShedID = shed.ID
	animal.ShedName = shed.Name
	animal.Colour = optionalString(proposed.Colour)
	animal.Marks = optionalString(proposed.Marks)
	animal.InitialWeightKg = weight
	animal.MilkEligibility = proposed.MilkEligibility
	return animal, nil
}
