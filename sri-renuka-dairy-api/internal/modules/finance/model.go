package finance

import (
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/actors"
)

type Entry struct {
	ID            uuid.UUID
	FarmID        uuid.UUID
	EntryDate     time.Time
	Category      string
	Description   string
	AmountINR     string
	Method        string
	Reference     *string
	Payee         *string
	Notes         *string
	CreatedBy     *uuid.UUID
	CreatedByUser *actors.Info
	CreatedAt     time.Time
	Version       int
}

type CreateEntryRequest struct {
	EntryDate   string `json:"entry_date" validate:"required"`
	Category    string `json:"category" validate:"required,oneof=FEED MEDICAL SUPPLY SALARY SALE PAYMENT OTHER"`
	Description string `json:"description" validate:"required,min=2,max=300"`
	AmountINR   string `json:"amount_inr" validate:"required"`
	Method      string `json:"method" validate:"required,oneof=CASH UPI BANK"`
	Reference   string `json:"reference" validate:"omitempty,max=80"`
	Payee       string `json:"payee" validate:"omitempty,max=200"`
	Notes       string `json:"notes" validate:"omitempty,max=500"`
}

type EntryResponse struct {
	ID          string           `json:"id"`
	EntryDate   string           `json:"entry_date"`
	Category    string           `json:"category"`
	Description string           `json:"description"`
	AmountINR   string           `json:"amount_inr"`
	Method      string           `json:"method"`
	Reference   *string          `json:"reference,omitempty"`
	Payee       *string          `json:"payee,omitempty"`
	Notes       *string          `json:"notes,omitempty"`
	CreatedBy   *actors.Response `json:"created_by,omitempty"`
	CreatedAt   time.Time        `json:"created_at"`
	Version     int              `json:"version"`
}

func ToResponse(entry Entry) EntryResponse {
	return EntryResponse{
		ID:          entry.ID.String(),
		EntryDate:   entry.EntryDate.Format("2006-01-02"),
		Category:    entry.Category,
		Description: entry.Description,
		AmountINR:   entry.AmountINR,
		Method:      entry.Method,
		Reference:   entry.Reference,
		Payee:       entry.Payee,
		Notes:       entry.Notes,
		CreatedBy:   actors.ToResponse(entry.CreatedByUser),
		CreatedAt:   entry.CreatedAt.UTC(),
		Version:     entry.Version,
	}
}
