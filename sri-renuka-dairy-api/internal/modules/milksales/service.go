package milksales

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/modules/milk"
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

func (s *Service) ListCustomers(ctx context.Context, actor middleware.Principal, params pagination.Params) ([]Customer, pagination.Meta, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator {
		return nil, pagination.Meta{}, apperrors.ErrPermissionDenied
	}
	return s.repository.ListCustomers(ctx, actor.FarmID, params)
}

func (s *Service) CreateCustomer(ctx context.Context, actor middleware.Principal, req CreateCustomerRequest, requestID string) (Customer, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator {
		return Customer{}, apperrors.ErrPermissionDenied
	}
	now := time.Now().UTC()
	customer := Customer{
		ID:           uuid.New(),
		FarmID:       actor.FarmID,
		Name:         strings.TrimSpace(req.Name),
		Phone:        normalizePhone(req.Phone),
		CustomerKind: strings.TrimSpace(req.CustomerKind),
		Notes:        normalizeNotes(req.Notes),
		CreatedAt:    now,
		Version:      1,
	}
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.repository.CreateCustomer(txCtx, customer); err != nil {
			return err
		}
		return s.audit.Record(txCtx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "milksales",
			Action:       "create_customer",
			ResourceType: "milk_customer",
			ResourceID:   &customer.ID,
			UpdatedValues: map[string]any{
				"name":          customer.Name,
				"customer_kind": customer.CustomerKind,
			},
			RequestID: requestID,
		})
	})
	if err != nil {
		return Customer{}, err
	}
	return customer, nil
}

func (s *Service) ListSales(ctx context.Context, actor middleware.Principal, farmDate, customerID string, params pagination.Params) ([]Sale, pagination.Meta, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator {
		return nil, pagination.Meta{}, apperrors.ErrPermissionDenied
	}
	var dateFilter *time.Time
	if strings.TrimSpace(farmDate) != "" {
		parsed, err := milk.ParseDate(farmDate)
		if err != nil {
			return nil, pagination.Meta{}, err
		}
		dateFilter = &parsed
	}
	var customerFilter *uuid.UUID
	if strings.TrimSpace(customerID) != "" {
		parsed, err := uuid.Parse(strings.TrimSpace(customerID))
		if err != nil {
			return nil, pagination.Meta{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
				Field:   "customer_id",
				Message: "customer_id is invalid",
			}})
		}
		customerFilter = &parsed
	}
	sales, meta, err := s.repository.ListSales(ctx, actor.FarmID, dateFilter, customerFilter, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	if err := s.enrichSales(ctx, sales); err != nil {
		return nil, pagination.Meta{}, err
	}
	return sales, meta, nil
}

func (s *Service) enrichSales(ctx context.Context, sales []Sale) error {
	ids := make([]uuid.UUID, 0, len(sales))
	for _, sale := range sales {
		ids = append(ids, sale.RecordedBy)
	}
	found, err := s.actors.Load(ctx, ids)
	if err != nil {
		return err
	}
	for i := range sales {
		sales[i].RecordedByUser = actors.Lookup(found, sales[i].RecordedBy)
	}
	return nil
}

func (s *Service) CreateSale(ctx context.Context, actor middleware.Principal, req CreateSaleRequest, requestID string) (Sale, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator {
		return Sale{}, apperrors.ErrPermissionDenied
	}
	customerID, err := uuid.Parse(strings.TrimSpace(req.CustomerID))
	if err != nil {
		return Sale{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "customer_id",
			Message: "customer_id is invalid",
		}})
	}
	if _, err := s.repository.GetCustomer(ctx, actor.FarmID, customerID); err != nil {
		return Sale{}, err
	}
	litres, err := ParseLitres(req.QuantityLitres)
	if err != nil {
		return Sale{}, err
	}
	rate, err := ParseRate(req.RatePerLitreINR)
	if err != nil {
		return Sale{}, err
	}
	total, err := ComputeTotalINR(litres, rate)
	if err != nil {
		return Sale{}, err
	}
	farmDate := milk.FarmToday()
	now := time.Now().UTC()
	sale := Sale{
		ID:              uuid.New(),
		FarmID:          actor.FarmID,
		CustomerID:      customerID,
		FarmDate:        farmDate,
		QuantityLitres:  litres,
		RatePerLitreINR: rate,
		TotalINR:        total,
		PaymentMethod:   strings.TrimSpace(req.PaymentMethod),
		Notes:           normalizeNotes(req.Notes),
		RecordedBy:      actor.UserID,
		RecordedAt:      now,
		CreatedAt:       now,
		Version:         1,
	}
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.repository.CreateSale(txCtx, sale); err != nil {
			return err
		}
		return s.audit.Record(txCtx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "milksales",
			Action:       "create_sale",
			ResourceType: "milk_sale",
			ResourceID:   &sale.ID,
			UpdatedValues: map[string]any{
				"customer_id":     customerID.String(),
				"quantity_litres": litres,
				"rate_per_litre":  rate,
				"total_inr":       total,
				"payment_method":  sale.PaymentMethod,
				"farm_date":       farmDate.Format("2006-01-02"),
			},
			RequestID: requestID,
		})
	})
	if err != nil {
		return Sale{}, err
	}
	created, err := s.repository.GetSale(ctx, actor.FarmID, sale.ID)
	if err != nil {
		return Sale{}, err
	}
	if err := s.enrichSales(ctx, []Sale{created}); err != nil {
		return Sale{}, err
	}
	return created, nil
}

func (s *Service) UpdateSale(ctx context.Context, actor middleware.Principal, saleID string, req UpdateSaleRequest, requestID string) (Sale, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator {
		return Sale{}, apperrors.ErrPermissionDenied
	}
	parsedID, err := uuid.Parse(strings.TrimSpace(saleID))
	if err != nil {
		return Sale{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "id",
			Message: "sale id is invalid",
		}})
	}
	existing, err := s.repository.GetSale(ctx, actor.FarmID, parsedID)
	if err != nil {
		return Sale{}, err
	}
	if !sameFarmDate(existing.FarmDate, milk.FarmToday()) {
		return Sale{}, apperrors.Validation("Only today's sales can be edited", nil)
	}
	litres, err := ParseLitres(req.QuantityLitres)
	if err != nil {
		return Sale{}, err
	}
	rate, err := ParseRate(req.RatePerLitreINR)
	if err != nil {
		return Sale{}, err
	}
	total, err := ComputeTotalINR(litres, rate)
	if err != nil {
		return Sale{}, err
	}
	if req.Version != existing.Version {
		return Sale{}, apperrors.New(409, "VERSION_CONFLICT", "Sale was updated by another user", apperrors.ErrConflict)
	}
	updated := existing
	updated.QuantityLitres = litres
	updated.RatePerLitreINR = rate
	updated.TotalINR = total
	updated.PaymentMethod = strings.TrimSpace(req.PaymentMethod)
	updated.Notes = normalizeNotes(req.Notes)
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.repository.UpdateSaleToday(txCtx, updated); err != nil {
			return err
		}
		return s.audit.Record(txCtx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "milksales",
			Action:       "update_sale",
			ResourceType: "milk_sale",
			ResourceID:   &existing.ID,
			PreviousValues: map[string]any{
				"quantity_litres": existing.QuantityLitres,
				"rate_per_litre":  existing.RatePerLitreINR,
				"total_inr":       existing.TotalINR,
			},
			UpdatedValues: map[string]any{
				"quantity_litres": litres,
				"rate_per_litre":  rate,
				"total_inr":       total,
			},
			RequestID: requestID,
		})
	})
	if err != nil {
		return Sale{}, err
	}
	updatedSale, err := s.repository.GetSale(ctx, actor.FarmID, parsedID)
	if err != nil {
		return Sale{}, err
	}
	if err := s.enrichSales(ctx, []Sale{updatedSale}); err != nil {
		return Sale{}, err
	}
	return updatedSale, nil
}

func sameFarmDate(a, b time.Time) bool {
	return a.Format("2006-01-02") == b.Format("2006-01-02")
}
