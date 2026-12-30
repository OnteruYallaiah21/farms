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

type TransactionRunner interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type Service struct {
	repository Repository
	audit      *audit.Service
	tx         TransactionRunner
	actors     *actors.Directory
}

func NewService(repository Repository, auditService *audit.Service, tx TransactionRunner, directory *actors.Directory) *Service {
	return &Service{repository: repository, audit: auditService, tx: tx, actors: directory}
}

func (s *Service) ListSheds(ctx context.Context, farmID uuid.UUID) ([]Shed, error) {
	return s.repository.ListSheds(ctx, farmID)
}

func (s *Service) List(ctx context.Context, farmID uuid.UUID, filter ListFilter, params pagination.Params) ([]Animal, pagination.Meta, error) {
	animals, total, err := s.repository.ListAnimals(ctx, farmID, filter, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	if err := s.attachAnimals(ctx, animals); err != nil {
		return nil, pagination.Meta{}, err
	}
	return animals, pagination.NewMeta(params, total), nil
}

func (s *Service) Get(ctx context.Context, farmID, animalID uuid.UUID) (Animal, error) {
	animal, err := s.repository.GetAnimal(ctx, farmID, animalID)
	if err != nil {
		return Animal{}, err
	}
	items := []Animal{animal}
	if err := s.attachAnimals(ctx, items); err != nil {
		return Animal{}, err
	}
	return items[0], nil
}

func (s *Service) UpdateStatus(ctx context.Context, actor middleware.Principal, animalID uuid.UUID, req UpdateAnimalStatusRequest, requestID string) (Animal, error) {
	if actor.Role != constants.RoleAdmin {
		return Animal{}, apperrors.ErrPermissionDenied
	}
	animal, err := s.repository.GetAnimal(ctx, actor.FarmID, animalID)
	if err != nil {
		return Animal{}, err
	}
	status := strings.ToUpper(strings.TrimSpace(req.Status))
	if animal.Status == status {
		return animal, nil
	}
	if animal.Version != req.ExpectedVersion {
		return Animal{}, apperrors.ErrConflict
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repository.UpdateAnimalStatus(ctx, actor.FarmID, animal.ID, actor.UserID, status, req.ExpectedVersion); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "animals",
			Action:       "update_animal_status",
			ResourceType: "animal",
			ResourceID:   &animal.ID,
			PreviousValues: map[string]any{
				"status": animal.Status,
			},
			UpdatedValues: map[string]any{
				"status": status,
				"reason": strings.TrimSpace(req.Reason),
			},
			Reason:    strings.TrimSpace(req.Reason),
			RequestID: requestID,
		})
	})
	if err != nil {
		return Animal{}, err
	}
	return s.Get(ctx, actor.FarmID, animal.ID)
}

func (s *Service) GetPurchase(ctx context.Context, actor middleware.Principal, animalID uuid.UUID) (Purchase, error) {
	if !middleware.HasPermission(actor, constants.PermissionPurchaseRead) {
		return Purchase{}, apperrors.ErrPermissionDenied
	}
	exists, err := s.repository.AnimalExists(ctx, actor.FarmID, animalID)
	if err != nil {
		return Purchase{}, err
	}
	if !exists {
		return Purchase{}, ErrAnimalNotFound
	}
	return s.repository.GetPurchase(ctx, actor.FarmID, animalID)
}

func (s *Service) Register(ctx context.Context, actor middleware.Principal, req RegisterAnimalRequest, requestID string) (Animal, error) {
	if req.Origin == "PURCHASED" && req.Purchase == nil {
		return Animal{}, ErrPurchaseRequired
	}
	if req.Purchase != nil && !middleware.HasPermission(actor, constants.PermissionPurchaseWrite) {
		return Animal{}, apperrors.ErrPermissionDenied
	}
	shedID, err := uuid.Parse(req.ShedID)
	if err != nil {
		return Animal{}, ErrShedNotFound
	}
	shed, err := s.repository.GetShed(ctx, actor.FarmID, shedID)
	if err != nil {
		return Animal{}, err
	}
	if shed.Status != constants.StatusActive {
		return Animal{}, ErrShedNotFound
	}
	arrival, err := parseDate(req.ArrivalDate)
	if err != nil {
		return Animal{}, err
	}
	dob, err := parseOptionalDate(req.DOB)
	if err != nil {
		return Animal{}, err
	}
	ageAsOf, err := parseOptionalDate(req.AgeAsOf)
	if err != nil {
		return Animal{}, err
	}
	if !req.Draft && dob == nil && req.AgeYears == nil && req.AgeMonths == nil {
		return Animal{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "dob",
			Message: "Record a date of birth or an estimated age",
		}})
	}
	weight, err := parseOptionalWeight(req.InitialWeightKg)
	if err != nil {
		return Animal{}, err
	}
	var damID *uuid.UUID
	if strings.TrimSpace(req.DamID) != "" {
		parsed, err := uuid.Parse(req.DamID)
		if err != nil {
			return Animal{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{Field: "dam_id", Message: "dam_id is invalid"}})
		}
		exists, err := s.repository.AnimalExists(ctx, actor.FarmID, parsed)
		if err != nil {
			return Animal{}, err
		}
		if !exists {
			return Animal{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{Field: "dam_id", Message: "dam animal was not found"}})
		}
		damID = &parsed
	}

	eligibility := strings.TrimSpace(req.MilkEligibility)
	if eligibility == "" {
		eligibility = "PENDING"
	}
	status := "ACTIVE"
	if req.Draft {
		status = "DRAFT"
	}
	now := time.Now().UTC()
	animal := Animal{
		ID:              uuid.New(),
		FarmID:          actor.FarmID,
		EarTag:          optionalString(req.EarTag),
		Name:            optionalString(req.Name),
		Species:         req.Species,
		Sex:             req.Sex,
		Breed:           optionalString(req.Breed),
		LifeStage:       req.LifeStage,
		DOB:             dob,
		AgeYears:        req.AgeYears,
		AgeMonths:       req.AgeMonths,
		AgeAsOf:         ageAsOf,
		Origin:          req.Origin,
		ArrivalDate:     arrival,
		DamID:           damID,
		ShedID:          shed.ID,
		ShedName:        shed.Name,
		Colour:          optionalString(req.Colour),
		Marks:           optionalString(req.Marks),
		InitialWeightKg: weight,
		MilkEligibility: eligibility,
		Status:          status,
		CreatedBy:       &actor.UserID,
		CreatedAt:       now,
		Version:         1,
	}

	var purchase *Purchase
	if req.Purchase != nil {
		built, err := buildPurchase(actor.FarmID, animal.ID, *req.Purchase)
		if err != nil {
			return Animal{}, err
		}
		purchase = &built
	}

	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		animalNo, err := s.repository.NextAnimalNo(ctx, actor.FarmID, animal.Species)
		if err != nil {
			return err
		}
		animal.AnimalNo = animalNo
		if err := s.repository.CreateAnimal(ctx, animal); err != nil {
			return err
		}
		if purchase != nil {
			if err := s.repository.CreatePurchase(ctx, *purchase); err != nil {
				return err
			}
		}
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "animals",
			Action:       "register_animal",
			ResourceType: "animal",
			ResourceID:   &animal.ID,
			UpdatedValues: map[string]any{
				"animal_no": animal.AnimalNo,
				"origin":    animal.Origin,
				"status":    animal.Status,
			},
			RequestID: requestID,
		})
	})
	if err != nil {
		return Animal{}, err
	}
	return s.Get(ctx, actor.FarmID, animal.ID)
}

func (s *Service) attachAnimals(ctx context.Context, items []Animal) error {
	ids := make([]uuid.UUID, 0, len(items))
	for _, item := range items {
		if item.CreatedBy != nil {
			ids = append(ids, *item.CreatedBy)
		}
	}
	found, err := s.actors.Load(ctx, ids)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].CreatedByUser = actors.LookupPtr(found, items[i].CreatedBy)
	}
	return nil
}

func buildPurchase(farmID, animalID uuid.UUID, req RegisterPurchaseRequest) (Purchase, error) {
	purchaseDate, err := parseDate(req.PurchaseDate)
	if err != nil {
		return Purchase{}, err
	}
	price, err := parseMoney(req.PriceINR)
	if err != nil {
		return Purchase{}, err
	}
	costs := make([]PurchaseCost, 0, len(req.ExtraCosts))
	for _, item := range req.ExtraCosts {
		amount, err := parseMoney(item.AmountINR)
		if err != nil {
			return Purchase{}, err
		}
		costs = append(costs, PurchaseCost{Type: item.Type, Payee: optionalString(item.Payee), AmountINR: amount})
	}
	payments := make([]PurchasePayment, 0, 1)
	if req.Payment != nil {
		amount, err := parseMoney(req.Payment.AmountINR)
		if err != nil {
			return Purchase{}, err
		}
		paidAt, err := parsePaidAt(req.Payment.PaidAt)
		if err != nil {
			return Purchase{}, err
		}
		payments = append(payments, PurchasePayment{
			ID:        uuid.New(),
			Payee:     optionalString(req.Payment.Payee),
			AmountINR: amount,
			Method:    req.Payment.Method,
			Reference: optionalString(req.Payment.Reference),
			PaidAt:    paidAt,
		})
	}
	return Purchase{
		ID:            uuid.New(),
		FarmID:        farmID,
		AnimalID:      animalID,
		SellerName:    strings.TrimSpace(req.SellerName),
		SellerVillage: optionalString(req.SellerVillage),
		PurchaseDate:  purchaseDate,
		PriceINR:      price,
		InvoiceNo:     optionalString(req.InvoiceNo),
		Costs:         costs,
		Payments:      payments,
		Version:       1,
	}, nil
}
