package finance

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/shared/actors"
	"sri-renuka-dairy-api/internal/shared/constants"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
	"sri-renuka-dairy-api/internal/shared/pagination"
)

type TransactionRunner interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type Service struct {
	repository *PostgresRepository
	audit      *audit.Service
	tx         TransactionRunner
	actors     *actors.Directory
}

func NewService(repository *PostgresRepository, auditService *audit.Service, tx TransactionRunner, directory *actors.Directory) *Service {
	return &Service{repository: repository, audit: auditService, tx: tx, actors: directory}
}

func (s *Service) List(ctx context.Context, actor middleware.Principal, params pagination.Params) ([]Entry, pagination.Meta, error) {
	if actor.Role != constants.RoleAdmin {
		return nil, pagination.Meta{}, apperrors.ErrPermissionDenied
	}
	entries, total, err := s.repository.List(ctx, actor.FarmID, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	if err := s.attach(ctx, entries); err != nil {
		return nil, pagination.Meta{}, err
	}
	return entries, pagination.NewMeta(params, total), nil
}

func (s *Service) Create(ctx context.Context, actor middleware.Principal, req CreateEntryRequest, requestID string) (Entry, error) {
	if actor.Role != constants.RoleAdmin {
		return Entry{}, apperrors.ErrPermissionDenied
	}
	entryDate, err := ParseDate(req.EntryDate)
	if err != nil {
		return Entry{}, err
	}
	amount, err := ParseMoney(req.AmountINR)
	if err != nil {
		return Entry{}, err
	}
	entry := Entry{
		ID:          uuid.New(),
		FarmID:      actor.FarmID,
		EntryDate:   entryDate,
		Category:    req.Category,
		Description: strings.TrimSpace(req.Description),
		AmountINR:   amount,
		Method:      req.Method,
		Reference:   OptionalString(req.Reference),
		Payee:       OptionalString(req.Payee),
		Notes:       OptionalString(req.Notes),
		CreatedBy:   &actor.UserID,
		CreatedAt:   time.Now().UTC(),
		Version:     1,
	}
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repository.Create(ctx, entry); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "finance",
			Action:       "create_financial_entry",
			ResourceType: "financial_entry",
			ResourceID:   &entry.ID,
			UpdatedValues: map[string]any{
				"category":    entry.Category,
				"amount_inr":  entry.AmountINR,
				"description": entry.Description,
			},
			RequestID: requestID,
		})
	})
	if err != nil {
		return Entry{}, err
	}
	items := []Entry{entry}
	if err := s.attach(ctx, items); err != nil {
		return Entry{}, err
	}
	return items[0], nil
}

func (s *Service) attach(ctx context.Context, entries []Entry) error {
	ids := make([]uuid.UUID, 0, len(entries))
	for _, entry := range entries {
		if entry.CreatedBy != nil {
			ids = append(ids, *entry.CreatedBy)
		}
	}
	found, err := s.actors.Load(ctx, ids)
	if err != nil {
		return err
	}
	for i := range entries {
		entries[i].CreatedByUser = actors.LookupPtr(found, entries[i].CreatedBy)
	}
	return nil
}
