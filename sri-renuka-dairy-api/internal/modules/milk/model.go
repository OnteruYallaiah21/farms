package milk

import (
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/actors"
)

type Entry struct {
	ID               uuid.UUID
	FarmID           uuid.UUID
	AnimalID         uuid.UUID
	AnimalNo         string
	AnimalName       *string
	Species          string
	FarmDate         time.Time
	Session          string
	QuantityLitres   *string
	FatPercent       *string
	TemperatureC     *string
	FeedName         *string
	FeedQtyKg        *string
	Status           string
	StartedBy        uuid.UUID
	StartedByUser    *actors.Info
	MilkingStartedAt time.Time
	CollectedAt      *time.Time
	SubmittedBy      *uuid.UUID
	SubmittedByUser  *actors.Info
	SubmittedAt      *time.Time
	CreatedAt        time.Time
	Version          int
}

type AnimalRef struct {
	ID              uuid.UUID
	AnimalNo        string
	Name            *string
	Species         string
	Sex             string
	Status          string
	MilkEligibility string
}

type StartEntryRequest struct {
	AnimalID string `json:"animal_id" validate:"required,uuid"`
	Session  string `json:"session" validate:"required"`
}

type CreateEntryRequest struct {
	AnimalID       string `json:"animal_id" validate:"required,uuid"`
	Session        string `json:"session" validate:"required"`
	QuantityLitres string `json:"quantity_litres" validate:"required"`
	FatPercent     string `json:"fat_percent" validate:"required"`
	TemperatureC   string `json:"temperature_c" validate:"required"`
}

type EntryResponse struct {
	ID               string           `json:"id"`
	AnimalID         string           `json:"animal_id"`
	AnimalNo         string           `json:"animal_no"`
	AnimalName       *string          `json:"animal_name,omitempty"`
	Species          string           `json:"species"`
	FarmDate         string           `json:"farm_date"`
	Session          string           `json:"session"`
	QuantityLitres   string           `json:"quantity_litres,omitempty"`
	FatPercent       string           `json:"fat_percent,omitempty"`
	TemperatureC     string           `json:"temperature_c,omitempty"`
	FeedName         string           `json:"feed_name,omitempty"`
	FeedQtyKg        string           `json:"feed_qty_kg,omitempty"`
	Status           string           `json:"status"`
	StartedBy        *actors.Response `json:"started_by,omitempty"`
	MilkingStartedAt time.Time        `json:"milking_started_at"`
	CollectedAt      *time.Time       `json:"collected_at,omitempty"`
	SubmittedBy      *actors.Response `json:"submitted_by,omitempty"`
	SubmittedAt      *time.Time       `json:"submitted_at,omitempty"`
	CreatedAt        time.Time        `json:"created_at"`
	Version          int              `json:"version"`
}

func ToResponse(entry Entry) EntryResponse {
	response := EntryResponse{
		ID:               entry.ID.String(),
		AnimalID:         entry.AnimalID.String(),
		AnimalNo:         entry.AnimalNo,
		AnimalName:       entry.AnimalName,
		Species:          entry.Species,
		FarmDate:         entry.FarmDate.Format("2006-01-02"),
		Session:          entry.Session,
		Status:           entry.Status,
		StartedBy:        actors.ToResponse(entry.StartedByUser),
		MilkingStartedAt: entry.MilkingStartedAt.UTC(),
		SubmittedBy:      actors.ToResponse(entry.SubmittedByUser),
		CreatedAt:        entry.CreatedAt.UTC(),
		Version:          entry.Version,
	}
	if entry.QuantityLitres != nil {
		response.QuantityLitres = *entry.QuantityLitres
	}
	if entry.FatPercent != nil {
		response.FatPercent = *entry.FatPercent
	}
	if entry.TemperatureC != nil {
		response.TemperatureC = *entry.TemperatureC
	}
	if entry.FeedName != nil {
		response.FeedName = *entry.FeedName
	}
	if entry.FeedQtyKg != nil {
		response.FeedQtyKg = *entry.FeedQtyKg
	}
	if entry.CollectedAt != nil {
		collected := entry.CollectedAt.UTC()
		response.CollectedAt = &collected
	}
	if entry.SubmittedAt != nil {
		submitted := entry.SubmittedAt.UTC()
		response.SubmittedAt = &submitted
	}
	return response
}
