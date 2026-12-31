package bills

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/platform/storage"
	"sri-renuka-dairy-api/internal/shared/constants"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
	"sri-renuka-dairy-api/internal/shared/upload"
)

func (s *Service) UploadAttachment(
	ctx context.Context,
	actor middleware.Principal,
	billID uuid.UUID,
	filename string,
	data []byte,
	requestID string,
) (Attachment, error) {
	if actor.Role != constants.RoleOperator {
		return Attachment{}, apperrors.ErrPermissionDenied
	}
	if int64(len(data)) == 0 {
		return Attachment{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "file",
			Message: "Attach a receipt photo or PDF",
		}})
	}
	if int64(len(data)) > s.maxUploadSize {
		return Attachment{}, apperrors.New(413, "PAYLOAD_TOO_LARGE", "The file is larger than 10 MB", apperrors.ErrValidation)
	}
	contentType, extension, err := upload.DetectBillReceipt(data)
	if err != nil {
		return Attachment{}, err
	}
	bill, err := s.repository.Get(ctx, actor.FarmID, billID)
	if err != nil {
		return Attachment{}, err
	}
	if bill.CreatedBy == nil || *bill.CreatedBy != actor.UserID {
		return Attachment{}, apperrors.ErrPermissionDenied
	}
	if bill.Status != "DRAFT" && bill.Status != "RETURNED" {
		return Attachment{}, apperrors.ErrInvalidState
	}
	cleanName := strings.TrimSpace(filepath.Base(filename))
	if cleanName == "" || cleanName == "." {
		cleanName = "receipt" + extension
	}
	now := time.Now().UTC()
	attachmentID := uuid.New()
	storageKey := "bill-receipts/" + actor.FarmID.String() + "/" + billID.String() + "/" + attachmentID.String() + extension
	if err := s.store.Put(ctx, storageKey, bytes.NewReader(data), contentType, int64(len(data))); err != nil {
		return Attachment{}, err
	}
	attachment := Attachment{
		ID:           attachmentID,
		FarmID:       actor.FarmID,
		BillID:       billID,
		Revision:     bill.Version,
		StorageKey:   storageKey,
		MediaType:    contentType,
		OriginalName: &cleanName,
		SizeBytes:    int64(len(data)),
		UploadedBy:   actor.UserID,
		CreatedAt:    now,
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repository.InsertAttachment(ctx, attachment); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "bills",
			Action:       "upload_bill_attachment",
			ResourceType: "operating_bill",
			ResourceID:   &billID,
			UpdatedValues: map[string]any{
				"attachment_id": attachment.ID,
				"media_type":    contentType,
				"size_bytes":    len(data),
			},
			RequestID: requestID,
		})
	})
	if err != nil {
		_ = s.store.Delete(ctx, storageKey)
		return Attachment{}, err
	}
	return attachment, nil
}

func (s *Service) DownloadAttachment(ctx context.Context, actor middleware.Principal, billID, fileID uuid.UUID) (Attachment, storage.Object, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator {
		return Attachment{}, storage.Object{}, apperrors.ErrPermissionDenied
	}
	bill, err := s.repository.Get(ctx, actor.FarmID, billID)
	if err != nil {
		return Attachment{}, storage.Object{}, err
	}
	if actor.Role == constants.RoleOperator {
		if bill.CreatedBy == nil || *bill.CreatedBy != actor.UserID {
			return Attachment{}, storage.Object{}, apperrors.ErrPermissionDenied
		}
	}
	attachment, err := s.repository.GetAttachment(ctx, actor.FarmID, billID, fileID)
	if err != nil {
		return Attachment{}, storage.Object{}, err
	}
	object, err := s.store.Get(ctx, attachment.StorageKey)
	if err != nil {
		return Attachment{}, storage.Object{}, err
	}
	return attachment, object, nil
}

func (s *Service) Submit(ctx context.Context, actor middleware.Principal, billID uuid.UUID, requestID string) (Bill, error) {
	if actor.Role != constants.RoleOperator {
		return Bill{}, apperrors.ErrPermissionDenied
	}
	bill, err := s.repository.Get(ctx, actor.FarmID, billID)
	if err != nil {
		return Bill{}, err
	}
	if bill.CreatedBy == nil || *bill.CreatedBy != actor.UserID {
		return Bill{}, apperrors.ErrPermissionDenied
	}
	if bill.Status != "DRAFT" {
		return Bill{}, apperrors.ErrInvalidState
	}
	hasRef := bill.ReceiptRef != nil && strings.TrimSpace(*bill.ReceiptRef) != ""
	count, err := s.repository.CountAttachments(ctx, billID)
	if err != nil {
		return Bill{}, err
	}
	if !hasRef && count == 0 {
		return Bill{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "receipt_ref",
			Message: "Enter a receipt reference or attach a bill photo before submit",
		}})
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repository.SubmitBill(ctx, actor.FarmID, billID, actor.UserID); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "bills",
			Action:       "submit_bill",
			ResourceType: "operating_bill",
			ResourceID:   &billID,
			UpdatedValues: map[string]any{
				"status": "SUBMITTED",
			},
			RequestID: requestID,
		})
	})
	if err != nil {
		return Bill{}, err
	}
	return s.Get(ctx, actor, billID)
}

func (s *Service) loadAttachments(ctx context.Context, farmID uuid.UUID, bills []Bill) error {
	ids := make([]uuid.UUID, 0, len(bills))
	for _, bill := range bills {
		ids = append(ids, bill.ID)
	}
	found, err := s.repository.ListAttachments(ctx, farmID, ids)
	if err != nil {
		return err
	}
	for i := range bills {
		bills[i].Attachments = found[bills[i].ID]
	}
	return nil
}
