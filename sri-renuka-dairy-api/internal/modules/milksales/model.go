package milksales

import (
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/actors"
)

type Customer struct {
	ID           uuid.UUID
	FarmID       uuid.UUID
	Name         string
	Phone        *string
	CustomerKind string
	Notes        *string
	CreatedAt    time.Time
	Version      int
}

type Sale struct {
	ID              uuid.UUID
	FarmID          uuid.UUID
	CustomerID      uuid.UUID
	CustomerName    string
	CustomerPhone   *string
	CustomerKind    string
	FarmDate        time.Time
	QuantityLitres  string
	RatePerLitreINR string
	TotalINR        string
	PaymentMethod   string
	Notes           *string
	RecordedBy      uuid.UUID
	RecordedByUser  *actors.Info
	RecordedAt      time.Time
	CreatedAt       time.Time
	Version         int
}

type CreateCustomerRequest struct {
	Name         string `json:"name" validate:"required,min=2,max=200"`
	Phone        string `json:"phone" validate:"omitempty,max=30"`
	CustomerKind string `json:"customer_kind" validate:"required,oneof=HOUSEHOLD DAIRY COLLECTION_CENTRE OTHER"`
	Notes        string `json:"notes" validate:"omitempty,max=500"`
}

type CreateSaleRequest struct {
	CustomerID      string `json:"customer_id" validate:"required,uuid"`
	QuantityLitres  string `json:"quantity_litres" validate:"required"`
	RatePerLitreINR string `json:"rate_per_litre_inr" validate:"required"`
	PaymentMethod   string `json:"payment_method" validate:"required,oneof=CASH UPI BANK"`
	Notes           string `json:"notes" validate:"omitempty,max=500"`
}

type UpdateSaleRequest struct {
	QuantityLitres  string `json:"quantity_litres" validate:"required"`
	RatePerLitreINR string `json:"rate_per_litre_inr" validate:"required"`
	PaymentMethod   string `json:"payment_method" validate:"required,oneof=CASH UPI BANK"`
	Notes           string `json:"notes" validate:"omitempty,max=500"`
	Version         int    `json:"version" validate:"required,min=1"`
}

type CustomerResponse struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Phone        *string   `json:"phone,omitempty"`
	CustomerKind string    `json:"customer_kind"`
	Notes        *string   `json:"notes,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	Version      int       `json:"version"`
}

type SaleResponse struct {
	ID              string           `json:"id"`
	CustomerID      string           `json:"customer_id"`
	CustomerName    string           `json:"customer_name"`
	CustomerPhone   *string          `json:"customer_phone,omitempty"`
	CustomerKind    string           `json:"customer_kind"`
	FarmDate        string           `json:"farm_date"`
	QuantityLitres  string           `json:"quantity_litres"`
	RatePerLitreINR string           `json:"rate_per_litre_inr"`
	TotalINR        string           `json:"total_inr"`
	PaymentMethod   string           `json:"payment_method"`
	Notes           *string          `json:"notes,omitempty"`
	RecordedBy      *actors.Response `json:"recorded_by,omitempty"`
	RecordedAt      time.Time        `json:"recorded_at"`
	CreatedAt       time.Time        `json:"created_at"`
	Version         int              `json:"version"`
}

func ToCustomerResponse(c Customer) CustomerResponse {
	return CustomerResponse{
		ID:           c.ID.String(),
		Name:         c.Name,
		Phone:        c.Phone,
		CustomerKind: c.CustomerKind,
		Notes:        c.Notes,
		CreatedAt:    c.CreatedAt.UTC(),
		Version:      c.Version,
	}
}

func ToSaleResponse(s Sale) SaleResponse {
	return SaleResponse{
		ID:              s.ID.String(),
		CustomerID:      s.CustomerID.String(),
		CustomerName:    s.CustomerName,
		CustomerPhone:   s.CustomerPhone,
		CustomerKind:    s.CustomerKind,
		FarmDate:        s.FarmDate.Format("2006-01-02"),
		QuantityLitres:  s.QuantityLitres,
		RatePerLitreINR: s.RatePerLitreINR,
		TotalINR:        s.TotalINR,
		PaymentMethod:   s.PaymentMethod,
		Notes:           s.Notes,
		RecordedBy:      actors.ToResponse(s.RecordedByUser),
		RecordedAt:      s.RecordedAt.UTC(),
		CreatedAt:       s.CreatedAt.UTC(),
		Version:         s.Version,
	}
}
