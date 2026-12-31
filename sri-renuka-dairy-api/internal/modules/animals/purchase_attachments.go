package animals

import (
	"bytes"
	"context"
	"io"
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

func (s *Service) ListPurchaseAttachments(ctx context.Context, actor middleware.Principal, animalID uuid.UUID) ([]PurchaseAttachment, error) {
	if !middleware.HasPermission(actor, constants.PermissionPurchaseRead) {
		return nil, apperrors.ErrPermissionDenied
	}
	purchase, err := s.repository.GetPurchase(ctx, actor.FarmID, animalID)
	if err != nil {
		return nil, err
	}
	return s.repository.ListPurchaseAttachments(ctx, actor.FarmID, purchase.ID)
}

func (s *Service) UploadPurchaseAttachment(
	ctx context.Context,
	actor middleware.Principal,
	animalID uuid.UUID,
	filename string,
	data []byte,
	requestID string,
) (PurchaseAttachment, error) {
	if actor.Role != constants.RoleAdmin && !middleware.HasPermission(actor, constants.PermissionPurchaseWrite) {
		return PurchaseAttachment{}, apperrors.ErrPermissionDenied
	}
	if int64(len(data)) == 0 {
		return PurchaseAttachment{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "file",
			Message: "Attach a purchase bill file",
		}})
	}
	if int64(len(data)) > s.maxUploadSize {
		return PurchaseAttachment{}, apperrors.New(413, "PAYLOAD_TOO_LARGE", "The file is larger than 10 MB", apperrors.ErrValidation)
	}
	contentType, extension, err := upload.DetectPurchaseBill(data, filename)
	if err != nil {
		return PurchaseAttachment{}, err
	}
	purchase, err := s.repository.GetPurchase(ctx, actor.FarmID, animalID)
	if err != nil {
		return PurchaseAttachment{}, err
	}
	cleanName := strings.TrimSpace(filepath.Base(filename))
	if cleanName == "" || cleanName == "." {
		cleanName = "purchase-bill" + extension
	}
	now := time.Now().UTC()
	attachmentID := uuid.New()
	storageKey := "animal-purchase-bills/" + actor.FarmID.String() + "/" + purchase.ID.String() + "/" + attachmentID.String() + extension
	if err := s.store.Put(ctx, storageKey, bytes.NewReader(data), contentType, int64(len(data))); err != nil {
		return PurchaseAttachment{}, err
	}
	attachment := PurchaseAttachment{
		ID:           attachmentID,
		FarmID:       actor.FarmID,
		PurchaseID:   purchase.ID,
		StorageKey:   storageKey,
		MediaType:    contentType,
		OriginalName: &cleanName,
		SizeBytes:    int64(len(data)),
		UploadedBy:   actor.UserID,
		CreatedAt:    now,
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repository.InsertPurchaseAttachment(ctx, attachment); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "animals",
			Action:       "upload_purchase_attachment",
			ResourceType: "animal_purchase",
			ResourceID:   &purchase.ID,
			UpdatedValues: map[string]any{
				"animal_id":     animalID.String(),
				"attachment_id": attachment.ID,
				"media_type":    contentType,
				"size_bytes":    len(data),
			},
			RequestID: requestID,
		})
	})
	if err != nil {
		_ = s.store.Delete(ctx, storageKey)
		return PurchaseAttachment{}, err
	}
	return attachment, nil
}

func (s *Service) DownloadPurchaseAttachment(
	ctx context.Context,
	actor middleware.Principal,
	animalID, fileID uuid.UUID,
) (PurchaseAttachment, storage.Object, error) {
	if !middleware.HasPermission(actor, constants.PermissionPurchaseRead) {
		return PurchaseAttachment{}, storage.Object{}, apperrors.ErrPermissionDenied
	}
	purchase, err := s.repository.GetPurchase(ctx, actor.FarmID, animalID)
	if err != nil {
		return PurchaseAttachment{}, storage.Object{}, err
	}
	attachment, err := s.repository.GetPurchaseAttachment(ctx, actor.FarmID, purchase.ID, fileID)
	if err != nil {
		return PurchaseAttachment{}, storage.Object{}, err
	}
	object, err := s.store.Get(ctx, attachment.StorageKey)
	if err != nil {
		return PurchaseAttachment{}, storage.Object{}, err
	}
	return attachment, object, nil
}

func streamObject(w io.Writer, object storage.Object) error {
	defer object.Body.Close()
	_, err := io.Copy(w, object.Body)
	return err
}
