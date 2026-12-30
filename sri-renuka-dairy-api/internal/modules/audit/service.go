package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/pagination"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) Record(ctx context.Context, input RecordInput) error {
	previous, err := marshalOptional(input.PreviousValues)
	if err != nil {
		return err
	}
	updated, err := marshalOptional(input.UpdatedValues)
	if err != nil {
		return err
	}
	var reason *string
	if input.Reason != "" {
		reason = &input.Reason
	}
	var requestID *string
	if input.RequestID != "" {
		requestID = &input.RequestID
	}
	entry := Entry{
		ID:             uuid.New(),
		FarmID:         input.FarmID,
		UserID:         input.UserID,
		Module:         input.Module,
		Action:         input.Action,
		ResourceType:   input.ResourceType,
		ResourceID:     input.ResourceID,
		PreviousValues: previous,
		UpdatedValues:  updated,
		Reason:         reason,
		RequestID:      requestID,
		CreatedAt:      time.Now().UTC(),
	}
	if err := s.repository.Insert(ctx, entry); err != nil {
		return fmt.Errorf("record audit: %w", err)
	}
	return nil
}

func (s *Service) List(ctx context.Context, farmID uuid.UUID, params pagination.Params) ([]Entry, pagination.Meta, error) {
	entries, total, err := s.repository.List(ctx, farmID, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	return entries, pagination.NewMeta(params, total), nil
}

func marshalOptional(value any) ([]byte, error) {
	if value == nil {
		return nil, nil
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("marshal audit values: %w", err)
	}
	return raw, nil
}
