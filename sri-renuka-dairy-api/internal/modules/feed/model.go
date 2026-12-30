package feed

import (
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/actors"
)

type Entry struct {
	ID              uuid.UUID
	FarmID          uuid.UUID
	AnimalID        uuid.UUID
	AnimalNo        string
	AnimalName      *string
	Species         string
	FarmDate        time.Time
	Session         string
	FeedType        string
	FeedName        string
	QuantityKg      string
	LeftoverKg      *string
	Notes           *string
	Status          string
	SubmittedBy     uuid.UUID
	SubmittedByUser *actors.Info
	FedAt           time.Time
	SubmittedAt     time.Time
	CreatedAt       time.Time
	Version         int
}

type AnimalRef struct {
	ID       uuid.UUID
	AnimalNo string
	Name     *string
	Species  string
	Status   string
}

type CreateEntryRequest struct {
	AnimalID   string `json:"animal_id" validate:"required,uuid"`
	Session    string `json:"session" validate:"required"`
	FeedType   string `json:"feed_type" validate:"required"`
	FeedName   string `json:"feed_name" validate:"omitempty,max=120"`
	QuantityKg string `json:"quantity_kg" validate:"required"`
	LeftoverKg string `json:"leftover_kg" validate:"omitempty"`
	Notes      string `json:"notes" validate:"omitempty,max=240"`
}

type EntryResponse struct {
	ID          string           `json:"id"`
	AnimalID    string           `json:"animal_id"`
	AnimalNo    string           `json:"animal_no"`
	AnimalName  *string          `json:"animal_name,omitempty"`
	Species     string           `json:"species"`
	FarmDate    string           `json:"farm_date"`
	Session     string           `json:"session"`
	FeedType    string           `json:"feed_type"`
	FeedName    string           `json:"feed_name"`
	QuantityKg  string           `json:"quantity_kg"`
	LeftoverKg  *string          `json:"leftover_kg,omitempty"`
	Notes       *string          `json:"notes,omitempty"`
	Status      string           `json:"status"`
	SubmittedBy *actors.Response `json:"submitted_by,omitempty"`
	FedAt       time.Time        `json:"fed_at"`
	SubmittedAt time.Time        `json:"submitted_at"`
	CreatedAt   time.Time        `json:"created_at"`
	Version     int              `json:"version"`
}

func ToResponse(entry Entry) EntryResponse {
	return EntryResponse{
		ID:          entry.ID.String(),
		AnimalID:    entry.AnimalID.String(),
		AnimalNo:    entry.AnimalNo,
		AnimalName:  entry.AnimalName,
		Species:     entry.Species,
		FarmDate:    entry.FarmDate.Format("2006-01-02"),
		Session:     entry.Session,
		FeedType:    entry.FeedType,
		FeedName:    entry.FeedName,
		QuantityKg:  entry.QuantityKg,
		LeftoverKg:  entry.LeftoverKg,
		Notes:       entry.Notes,
		Status:      entry.Status,
		SubmittedBy: actors.ToResponse(entry.SubmittedByUser),
		FedAt:       entry.FedAt.UTC(),
		SubmittedAt: entry.SubmittedAt.UTC(),
		CreatedAt:   entry.CreatedAt.UTC(),
		Version:     entry.Version,
	}
}

func DefaultFeedName(feedType string) string {
	switch feedType {
	case "DRY_FODDER":
		return "Dry fodder"
	case "GREEN_FODDER":
		return "Green fodder"
	case "CONCENTRATE":
		return "Concentrate"
	case "MINERAL_MIX":
		return "Mineral mix"
	default:
		return "Other feed"
	}
}
