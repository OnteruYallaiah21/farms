package animals

import (
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/actors"
)

type Shed struct {
	ID     uuid.UUID
	FarmID uuid.UUID
	Name   string
	Kind   string
	Status string
}

type Animal struct {
	ID              uuid.UUID
	FarmID          uuid.UUID
	AnimalNo        string
	EarTag          *string
	Name            *string
	Species         string
	Sex             string
	Breed           *string
	LifeStage       string
	DOB             *time.Time
	AgeYears        *int
	AgeMonths       *int
	AgeAsOf         *time.Time
	Origin          string
	ArrivalDate     time.Time
	DamID           *uuid.UUID
	ShedID          uuid.UUID
	ShedName        string
	Colour          *string
	Marks           *string
	InitialWeightKg *string
	MilkEligibility string
	Status          string
	CreatedBy       *uuid.UUID
	CreatedByUser   *actors.Info
	CreatedAt       time.Time
	UpdatedAt       *time.Time
	Version         int
}

type PurchaseCost struct {
	Type      string
	Payee     *string
	AmountINR string
}

type PurchasePayment struct {
	ID        uuid.UUID
	Payee     *string
	AmountINR string
	Method    string
	Reference *string
	PaidAt    time.Time
}

type Purchase struct {
	ID            uuid.UUID
	FarmID        uuid.UUID
	AnimalID      uuid.UUID
	SellerName    string
	SellerPhone   *string
	SellerVillage *string
	PurchaseDate  time.Time
	PriceINR      string
	InvoiceNo     *string
	Costs         []PurchaseCost
	Payments      []PurchasePayment
	Version       int
}

type PurchaseAttachment struct {
	ID           uuid.UUID
	FarmID       uuid.UUID
	PurchaseID   uuid.UUID
	StorageKey   string
	MediaType    string
	OriginalName *string
	SizeBytes    int64
	UploadedBy   uuid.UUID
	CreatedAt    time.Time
}

type ProposedAnimalDetails struct {
	AnimalNo        string `json:"animal_no"`
	EarTag          string `json:"ear_tag"`
	Name            string `json:"name"`
	Species         string `json:"species"`
	Sex             string `json:"sex"`
	Breed           string `json:"breed"`
	LifeStage       string `json:"life_stage"`
	DOB             string `json:"dob"`
	AgeYears        *int   `json:"age_years"`
	AgeMonths       *int   `json:"age_months"`
	ArrivalDate     string `json:"arrival_date"`
	ShedID          string `json:"shed_id"`
	Colour          string `json:"colour"`
	Marks           string `json:"marks"`
	InitialWeightKg string `json:"initial_weight_kg"`
	MilkEligibility string `json:"milk_eligibility"`
}

type HistoryRelatedAnimal struct {
	ID       uuid.UUID
	AnimalNo string
	Name     *string
}

type HistoryEvent struct {
	Kind          string
	HerdKind      string
	Title         string
	Detail        string
	FarmDate      *time.Time
	OccurredAt    time.Time
	ActorID       *uuid.UUID
	Actor         *actors.Info
	RelatedAnimal *HistoryRelatedAnimal
}

type HistorySummary struct {
	BirthReports    int
	DeathReports    int
	IncidentReports int
	MilkRecords     int
	FeedRecords     int
}

type AnimalHistory struct {
	Animal  Animal
	Summary HistorySummary
	Events  []HistoryEvent
}

type ChangeRequest struct {
	ID              uuid.UUID
	FarmID          uuid.UUID
	AnimalID        uuid.UUID
	AnimalNo        string
	RequestedBy     uuid.UUID
	RequestedByUser *actors.Info
	Kind            string
	Reason          string
	CurrentSnapshot AnimalResponse
	ProposedValue   ProposedAnimalDetails
	AnimalVersion   int
	Status          string
	DecidedBy       *uuid.UUID
	DecidedByUser   *actors.Info
	DecisionComment *string
	DecidedAt       *time.Time
	CreatedAt       time.Time
	Version         int
}
