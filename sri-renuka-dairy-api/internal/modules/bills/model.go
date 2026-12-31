package bills

import (
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/actors"
)

type Bill struct {
	ID              uuid.UUID
	FarmID          uuid.UUID
	VendorName      string
	VendorPhone     *string
	BillDate        time.Time
	InvoiceNo       *string
	Category        string
	Description     string
	TotalINR        string
	PaidINR         string
	Method          *string
	ReceiptRef      *string
	Notes           *string
	Status          string
	SubmittedBy     *uuid.UUID
	SubmittedByUser *actors.Info
	SubmittedAt     *time.Time
	CreatedBy       *uuid.UUID
	CreatedByUser   *actors.Info
	CreatedAt       time.Time
	Version         int
	Decision        *Decision
	Attachments     []Attachment
}

type Attachment struct {
	ID           uuid.UUID
	FarmID       uuid.UUID
	BillID       uuid.UUID
	Revision     int
	StorageKey   string
	MediaType    string
	OriginalName *string
	SizeBytes    int64
	UploadedBy   uuid.UUID
	CreatedAt    time.Time
}

type Decision struct {
	ID        uuid.UUID
	Outcome   string
	Comment   string
	AdminID   uuid.UUID
	Admin     *actors.Info
	CreatedAt time.Time
}

type UpdateBillRequest struct {
	VendorName  string `json:"vendor_name" validate:"required,min=2,max=200"`
	VendorPhone string `json:"vendor_phone" validate:"omitempty,max=40"`
	BillDate    string `json:"bill_date" validate:"required"`
	InvoiceNo   string `json:"invoice_no" validate:"omitempty,max=80"`
	Category    string `json:"category" validate:"required,oneof=FEED MEDICAL SUPPLY MAINTENANCE OTHER"`
	Description string `json:"description" validate:"required,min=2,max=300"`
	TotalINR    string `json:"total_inr" validate:"required"`
	PaidINR     string `json:"paid_inr" validate:"omitempty"`
	Method      string `json:"method" validate:"omitempty,oneof=CASH UPI BANK"`
	ReceiptRef  string `json:"receipt_ref" validate:"omitempty,max=80"`
	Notes       string `json:"notes" validate:"omitempty,max=500"`
	Version     int    `json:"version" validate:"required,min=1"`
}

type CreateBillRequest struct {
	VendorName  string `json:"vendor_name" validate:"required,min=2,max=200"`
	VendorPhone string `json:"vendor_phone" validate:"omitempty,max=40"`
	BillDate    string `json:"bill_date" validate:"required"`
	InvoiceNo   string `json:"invoice_no" validate:"omitempty,max=80"`
	Category    string `json:"category" validate:"required,oneof=FEED MEDICAL SUPPLY MAINTENANCE OTHER"`
	Description string `json:"description" validate:"required,min=2,max=300"`
	TotalINR    string `json:"total_inr" validate:"required"`
	PaidINR     string `json:"paid_inr" validate:"omitempty"`
	Method      string `json:"method" validate:"omitempty,oneof=CASH UPI BANK"`
	ReceiptRef  string `json:"receipt_ref" validate:"omitempty,max=80"`
	Notes       string `json:"notes" validate:"omitempty,max=500"`
	Submit      bool   `json:"submit"`
}

type DecisionRequest struct {
	Decision        string `json:"decision" validate:"required,oneof=approve return reject APPROVED RETURNED REJECTED"`
	Comment         string `json:"comment" validate:"required,min=3,max=500"`
	ExpectedVersion int    `json:"expected_version" validate:"required,min=1"`
}

type BillResponse struct {
	ID          string               `json:"id"`
	VendorName  string               `json:"vendor_name"`
	VendorPhone *string              `json:"vendor_phone,omitempty"`
	BillDate    string               `json:"bill_date"`
	InvoiceNo   *string              `json:"invoice_no,omitempty"`
	Category    string               `json:"category"`
	Description string               `json:"description"`
	TotalINR    string               `json:"total_inr"`
	PaidINR     string               `json:"paid_inr"`
	Method      *string              `json:"method,omitempty"`
	ReceiptRef  *string              `json:"receipt_ref,omitempty"`
	Notes       *string              `json:"notes,omitempty"`
	Status      string               `json:"status"`
	SubmittedBy *actors.Response     `json:"submitted_by,omitempty"`
	SubmittedAt *time.Time           `json:"submitted_at,omitempty"`
	CreatedBy   *actors.Response     `json:"created_by,omitempty"`
	CreatedAt   time.Time            `json:"created_at"`
	Version     int                  `json:"version"`
	Decision    *DecisionResponse    `json:"decision,omitempty"`
	Attachments []AttachmentResponse `json:"attachments,omitempty"`
}

type AttachmentResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	MediaType string `json:"media_type"`
	Size      int64  `json:"size"`
}

type DecisionResponse struct {
	Outcome   string           `json:"outcome"`
	Comment   string           `json:"comment"`
	DecidedBy *actors.Response `json:"decided_by,omitempty"`
	CreatedAt time.Time        `json:"created_at"`
}

func ToResponse(bill Bill) BillResponse {
	var decision *DecisionResponse
	if bill.Decision != nil {
		decision = &DecisionResponse{
			Outcome:   bill.Decision.Outcome,
			Comment:   bill.Decision.Comment,
			DecidedBy: actors.ToResponse(bill.Decision.Admin),
			CreatedAt: bill.Decision.CreatedAt.UTC(),
		}
	}
	attachments := make([]AttachmentResponse, 0, len(bill.Attachments))
	for _, item := range bill.Attachments {
		name := "receipt"
		if item.OriginalName != nil && *item.OriginalName != "" {
			name = *item.OriginalName
		}
		attachments = append(attachments, AttachmentResponse{
			ID:        item.ID.String(),
			Name:      name,
			MediaType: item.MediaType,
			Size:      item.SizeBytes,
		})
	}
	return BillResponse{
		ID:          bill.ID.String(),
		VendorName:  bill.VendorName,
		VendorPhone: bill.VendorPhone,
		BillDate:    bill.BillDate.Format("2006-01-02"),
		InvoiceNo:   bill.InvoiceNo,
		Category:    bill.Category,
		Description: bill.Description,
		TotalINR:    bill.TotalINR,
		PaidINR:     bill.PaidINR,
		Method:      bill.Method,
		ReceiptRef:  bill.ReceiptRef,
		Notes:       bill.Notes,
		Status:      bill.Status,
		SubmittedBy: actors.ToResponse(bill.SubmittedByUser),
		SubmittedAt: bill.SubmittedAt,
		CreatedBy:   actors.ToResponse(bill.CreatedByUser),
		CreatedAt:   bill.CreatedAt.UTC(),
		Version:     bill.Version,
		Decision:    decision,
		Attachments: attachments,
	}
}
