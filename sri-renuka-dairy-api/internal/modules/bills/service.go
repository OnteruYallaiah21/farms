package bills

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/modules/finance"
	"sri-renuka-dairy-api/internal/platform/storage"
	"sri-renuka-dairy-api/internal/shared/actors"
	"sri-renuka-dairy-api/internal/shared/constants"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
	"sri-renuka-dairy-api/internal/shared/pagination"
	"sri-renuka-dairy-api/internal/shared/phone"
)

type TransactionRunner interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type Service struct {
	repository    *PostgresRepository
	audit         *audit.Service
	tx            TransactionRunner
	actors        *actors.Directory
	store         storage.Store
	maxUploadSize int64
}

func NewService(repository *PostgresRepository, auditService *audit.Service, tx TransactionRunner, directory *actors.Directory, store storage.Store, maxUploadBytes int64) *Service {
	if maxUploadBytes <= 0 {
		maxUploadBytes = 10 << 20
	}
	return &Service{repository: repository, audit: auditService, tx: tx, actors: directory, store: store, maxUploadSize: maxUploadBytes}
}

func (s *Service) List(ctx context.Context, actor middleware.Principal, status string, params pagination.Params) ([]Bill, pagination.Meta, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator {
		return nil, pagination.Meta{}, apperrors.ErrPermissionDenied
	}
	filter := ListFilter{Status: strings.ToUpper(strings.TrimSpace(status))}
	if actor.Role == constants.RoleOperator {
		filter.SubmittedBy = &actor.UserID
	}
	bills, total, err := s.repository.List(ctx, actor.FarmID, filter, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	for i := range bills {
		decision, err := s.repository.latestDecision(ctx, bills[i].ID)
		if err != nil {
			return nil, pagination.Meta{}, err
		}
		bills[i].Decision = decision
	}
	if err := s.attach(ctx, bills); err != nil {
		return nil, pagination.Meta{}, err
	}
	if err := s.loadAttachments(ctx, actor.FarmID, bills); err != nil {
		return nil, pagination.Meta{}, err
	}
	return bills, pagination.NewMeta(params, total), nil
}

func (s *Service) Get(ctx context.Context, actor middleware.Principal, billID uuid.UUID) (Bill, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator {
		return Bill{}, apperrors.ErrPermissionDenied
	}
	bill, err := s.repository.Get(ctx, actor.FarmID, billID)
	if err != nil {
		return Bill{}, err
	}
	if actor.Role == constants.RoleOperator && (bill.CreatedBy == nil || *bill.CreatedBy != actor.UserID) {
		return Bill{}, apperrors.ErrPermissionDenied
	}
	items := []Bill{bill}
	if err := s.attach(ctx, items); err != nil {
		return Bill{}, err
	}
	if err := s.loadAttachments(ctx, actor.FarmID, items); err != nil {
		return Bill{}, err
	}
	return items[0], nil
}

func (s *Service) Create(ctx context.Context, actor middleware.Principal, req CreateBillRequest, requestID string) (Bill, error) {
	if actor.Role != constants.RoleOperator {
		return Bill{}, apperrors.ErrPermissionDenied
	}
	if strings.Contains(strings.ToLower(req.Description+" "+req.Category), "animal purchase") {
		return Bill{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "description",
			Message: "animal acquisition cannot be entered as an operating bill",
		}})
	}
	billDate, err := finance.ParseDate(req.BillDate)
	if err != nil {
		return Bill{}, err
	}
	total, err := finance.ParseMoney(req.TotalINR)
	if err != nil {
		return Bill{}, err
	}
	paid, err := finance.ParsePaid(req.PaidINR)
	if err != nil {
		return Bill{}, err
	}
	vendorPhone, err := phone.Optional(req.VendorPhone, "vendor_phone")
	if err != nil {
		return Bill{}, err
	}
	now := time.Now().UTC()
	status := "DRAFT"
	var submittedAt *time.Time
	var submittedBy *uuid.UUID
	if req.Submit {
		if strings.TrimSpace(req.ReceiptRef) == "" {
			return Bill{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
				Field:   "receipt_ref",
				Message: "receipt_ref is required to submit a bill",
			}})
		}
		status = "SUBMITTED"
		submittedAt = &now
		submittedBy = &actor.UserID
	}
	bill := Bill{
		ID:          uuid.New(),
		FarmID:      actor.FarmID,
		VendorName:  strings.TrimSpace(req.VendorName),
		VendorPhone: vendorPhone,
		BillDate:    billDate,
		InvoiceNo:   finance.OptionalString(req.InvoiceNo),
		Category:    req.Category,
		Description: strings.TrimSpace(req.Description),
		TotalINR:    total,
		PaidINR:     paid,
		Method:      finance.OptionalString(req.Method),
		ReceiptRef:  finance.OptionalString(req.ReceiptRef),
		Notes:       finance.OptionalString(req.Notes),
		Status:      status,
		SubmittedBy: submittedBy,
		SubmittedAt: submittedAt,
		CreatedBy:   &actor.UserID,
		CreatedAt:   now,
		Version:     1,
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repository.Create(ctx, bill); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "bills",
			Action:       "create_bill",
			ResourceType: "operating_bill",
			ResourceID:   &bill.ID,
			UpdatedValues: map[string]any{
				"vendor_name": bill.VendorName,
				"total_inr":   bill.TotalINR,
				"status":      bill.Status,
			},
			RequestID: requestID,
		})
	})
	if err != nil {
		return Bill{}, err
	}
	return s.Get(ctx, actor, bill.ID)
}

func (s *Service) Update(ctx context.Context, actor middleware.Principal, billID uuid.UUID, req UpdateBillRequest, requestID string) (Bill, error) {
	if actor.Role != constants.RoleOperator {
		return Bill{}, apperrors.ErrPermissionDenied
	}
	current, err := s.repository.Get(ctx, actor.FarmID, billID)
	if err != nil {
		return Bill{}, err
	}
	if current.CreatedBy == nil || *current.CreatedBy != actor.UserID {
		return Bill{}, apperrors.ErrPermissionDenied
	}
	if current.Status != "DRAFT" && current.Status != "SUBMITTED" && current.Status != "RETURNED" {
		return Bill{}, apperrors.ErrInvalidState
	}
	if current.Version != req.Version {
		return Bill{}, apperrors.ErrConflict
	}
	if strings.Contains(strings.ToLower(req.Description+" "+req.Category), "animal purchase") {
		return Bill{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "description",
			Message: "animal acquisition cannot be entered as an operating bill",
		}})
	}
	billDate, err := finance.ParseDate(req.BillDate)
	if err != nil {
		return Bill{}, err
	}
	total, err := finance.ParseMoney(req.TotalINR)
	if err != nil {
		return Bill{}, err
	}
	paid, err := finance.ParsePaid(req.PaidINR)
	if err != nil {
		return Bill{}, err
	}
	vendorPhone, err := phone.Optional(req.VendorPhone, "vendor_phone")
	if err != nil {
		return Bill{}, err
	}
	receiptRef := finance.OptionalString(req.ReceiptRef)
	count, err := s.repository.CountAttachments(ctx, billID)
	if err != nil {
		return Bill{}, err
	}
	hasRef := receiptRef != nil && strings.TrimSpace(*receiptRef) != ""
	if current.Status != "DRAFT" && !hasRef && count == 0 {
		return Bill{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "receipt_ref",
			Message: "Keep a receipt reference or attached bill photo on this purchase",
		}})
	}
	updated := current
	updated.VendorName = strings.TrimSpace(req.VendorName)
	updated.VendorPhone = vendorPhone
	updated.BillDate = billDate
	updated.InvoiceNo = finance.OptionalString(req.InvoiceNo)
	updated.Category = req.Category
	updated.Description = strings.TrimSpace(req.Description)
	updated.TotalINR = total
	updated.PaidINR = paid
	updated.Method = finance.OptionalString(req.Method)
	updated.ReceiptRef = receiptRef
	updated.Notes = finance.OptionalString(req.Notes)
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repository.UpdateEditable(ctx, updated, actor.UserID); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "bills",
			Action:       "update_bill",
			ResourceType: "operating_bill",
			ResourceID:   &billID,
			UpdatedValues: map[string]any{
				"vendor_name": updated.VendorName,
				"total_inr":   updated.TotalINR,
				"status":      updated.Status,
			},
			RequestID: requestID,
		})
	})
	if err != nil {
		return Bill{}, err
	}
	return s.Get(ctx, actor, billID)
}

func (s *Service) Decide(ctx context.Context, actor middleware.Principal, billID uuid.UUID, req DecisionRequest, requestID string) (Bill, error) {
	if actor.Role != constants.RoleAdmin {
		return Bill{}, apperrors.ErrPermissionDenied
	}
	current, err := s.repository.Get(ctx, actor.FarmID, billID)
	if err != nil {
		return Bill{}, err
	}
	if current.Version != req.ExpectedVersion {
		return Bill{}, apperrors.ErrConflict
	}
	if current.Status != "SUBMITTED" {
		return Bill{}, apperrors.ErrInvalidState
	}
	outcome := normalizeDecision(req.Decision)
	now := time.Now().UTC()
	current.Status = outcome
	decision := Decision{
		ID:        uuid.New(),
		Outcome:   outcome,
		Comment:   strings.TrimSpace(req.Comment),
		AdminID:   actor.UserID,
		CreatedAt: now,
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repository.SaveDecision(ctx, current, decision); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "bills",
			Action:       "decide_bill",
			ResourceType: "operating_bill",
			ResourceID:   &current.ID,
			UpdatedValues: map[string]any{
				"status":  outcome,
				"comment": decision.Comment,
			},
			Reason:    decision.Comment,
			RequestID: requestID,
		})
	})
	if err != nil {
		return Bill{}, err
	}
	return s.Get(ctx, actor, billID)
}

func (s *Service) attach(ctx context.Context, bills []Bill) error {
	ids := make([]uuid.UUID, 0, len(bills)*3)
	for _, bill := range bills {
		if bill.SubmittedBy != nil {
			ids = append(ids, *bill.SubmittedBy)
		}
		if bill.CreatedBy != nil {
			ids = append(ids, *bill.CreatedBy)
		}
		if bill.Decision != nil {
			ids = append(ids, bill.Decision.AdminID)
		}
	}
	found, err := s.actors.Load(ctx, ids)
	if err != nil {
		return err
	}
	for i := range bills {
		bills[i].SubmittedByUser = actors.LookupPtr(found, bills[i].SubmittedBy)
		bills[i].CreatedByUser = actors.LookupPtr(found, bills[i].CreatedBy)
		if bills[i].Decision != nil {
			bills[i].Decision.Admin = actors.Lookup(found, bills[i].Decision.AdminID)
		}
	}
	return nil
}

func normalizeDecision(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "approve", "approved":
		return "APPROVED"
	case "return", "returned":
		return "RETURNED"
	default:
		return "REJECTED"
	}
}
