package animals

import (
	"context"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/pagination"
)

type ListFilter struct {
	Query           string
	ShedID          *uuid.UUID
	Status          string
	Sex             string
	Species         string
	MilkEligibility string
	ArrivalDate     string
	LifeStage       string
}

type Repository interface {
	ListSheds(ctx context.Context, farmID uuid.UUID) ([]Shed, error)
	GetShed(ctx context.Context, farmID, shedID uuid.UUID) (Shed, error)
	NextAnimalNo(ctx context.Context, farmID uuid.UUID, species string) (string, error)
	CreateAnimal(ctx context.Context, animal Animal) error
	CreatePurchase(ctx context.Context, purchase Purchase) error
	GetAnimal(ctx context.Context, farmID, animalID uuid.UUID) (Animal, error)
	GetPurchase(ctx context.Context, farmID, animalID uuid.UUID) (Purchase, error)
	InsertPurchaseAttachment(ctx context.Context, attachment PurchaseAttachment) error
	ListPurchaseAttachments(ctx context.Context, farmID, purchaseID uuid.UUID) ([]PurchaseAttachment, error)
	GetPurchaseAttachment(ctx context.Context, farmID, purchaseID, fileID uuid.UUID) (PurchaseAttachment, error)
	ListAnimals(ctx context.Context, farmID uuid.UUID, filter ListFilter, params pagination.Params) ([]Animal, int, error)
	ListHistory(ctx context.Context, farmID, animalID uuid.UUID) ([]HistoryEvent, error)
	AnimalExists(ctx context.Context, farmID, animalID uuid.UUID) (bool, error)
	UpdateAnimal(ctx context.Context, animal Animal, updatedBy uuid.UUID, expectedVersion int) error
	UpdateAnimalStatus(ctx context.Context, farmID, animalID, updatedBy uuid.UUID, status string, expectedVersion int) error
	CreateChangeRequest(ctx context.Context, item ChangeRequest) error
	GetChangeRequest(ctx context.Context, farmID, requestID uuid.UUID) (ChangeRequest, error)
	ListChangeRequests(ctx context.Context, farmID uuid.UUID, status string, requestedBy *uuid.UUID, params pagination.Params) ([]ChangeRequest, int, error)
	SaveChangeDecision(ctx context.Context, item ChangeRequest) error
}
