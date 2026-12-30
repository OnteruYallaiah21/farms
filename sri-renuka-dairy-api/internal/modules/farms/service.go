package farms

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/shared/constants"
	"sri-renuka-dairy-api/internal/shared/pagination"
)

type MembershipWriter interface {
	AddMembership(ctx context.Context, userID, farmID uuid.UUID) error
}

type Service struct {
	repository Repository
	membership MembershipWriter
	audit      *audit.Service
	poolTx     TransactionRunner
}

type TransactionRunner interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

func NewService(repository Repository, membership MembershipWriter, auditService *audit.Service, tx TransactionRunner) *Service {
	return &Service{repository: repository, membership: membership, audit: auditService, poolTx: tx}
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]Farm, pagination.Meta, error) {
	farms, total, err := s.repository.ListForUser(ctx, userID, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	return farms, pagination.NewMeta(params, total), nil
}

func (s *Service) Get(ctx context.Context, userID, farmID uuid.UUID) (Farm, error) {
	member, err := s.repository.IsMember(ctx, userID, farmID)
	if err != nil {
		return Farm{}, err
	}
	if !member {
		return Farm{}, ErrFarmAccessDenied
	}
	return s.repository.GetByID(ctx, farmID)
}

func (s *Service) Create(ctx context.Context, actorID uuid.UUID, req CreateFarmRequest, requestID string) (Farm, error) {
	timezone := strings.TrimSpace(req.Timezone)
	if timezone == "" {
		timezone = constants.BusinessTimezone
	}
	farm := Farm{
		ID:        uuid.New(),
		Name:      strings.TrimSpace(req.Name),
		Code:      strings.ToUpper(strings.TrimSpace(req.Code)),
		Timezone:  timezone,
		Status:    constants.StatusActive,
		CreatedBy: &actorID,
		CreatedAt: time.Now().UTC(),
		Version:   1,
	}
	err := s.poolTx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repository.Create(ctx, farm); err != nil {
			return err
		}
		if err := s.membership.AddMembership(ctx, actorID, farm.ID); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &farm.ID,
			UserID:       &actorID,
			Module:       "farms",
			Action:       "create_farm",
			ResourceType: "farm",
			ResourceID:   &farm.ID,
			UpdatedValues: map[string]any{
				"name": farm.Name,
				"code": farm.Code,
			},
			RequestID: requestID,
		})
	})
	if err != nil {
		return Farm{}, err
	}
	return farm, nil
}

func (s *Service) Update(ctx context.Context, actorID, farmID uuid.UUID, req UpdateFarmRequest, requestID string) (Farm, error) {
	member, err := s.repository.IsMember(ctx, actorID, farmID)
	if err != nil {
		return Farm{}, err
	}
	if !member {
		return Farm{}, ErrFarmAccessDenied
	}
	current, err := s.repository.GetByID(ctx, farmID)
	if err != nil {
		return Farm{}, err
	}
	if current.Version != req.Version {
		return Farm{}, ErrStaleFarmVersion
	}
	previous := ToResponse(current)
	if req.Name != nil {
		current.Name = strings.TrimSpace(*req.Name)
	}
	if req.Timezone != nil {
		current.Timezone = strings.TrimSpace(*req.Timezone)
	}
	if req.Status != nil {
		current.Status = *req.Status
	}
	now := time.Now().UTC()
	current.UpdatedBy = &actorID
	current.UpdatedAt = &now

	err = s.poolTx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repository.Update(ctx, current); err != nil {
			return err
		}
		updated, err := s.repository.GetByID(ctx, farmID)
		if err != nil {
			return err
		}
		current = updated
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:         &farmID,
			UserID:         &actorID,
			Module:         "farms",
			Action:         "update_farm",
			ResourceType:   "farm",
			ResourceID:     &farmID,
			PreviousValues: previous,
			UpdatedValues:  ToResponse(updated),
			RequestID:      requestID,
		})
	})
	if err != nil {
		return Farm{}, fmt.Errorf("update farm: %w", err)
	}
	return current, nil
}
