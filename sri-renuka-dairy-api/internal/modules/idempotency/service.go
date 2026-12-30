package idempotency

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/middleware"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

type TransactionRunner interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type Repository interface {
	Reserve(ctx context.Context, record Record) (bool, error)
	GetForUpdate(ctx context.Context, farmID, actorID uuid.UUID, requestKey string) (Record, error)
	Complete(ctx context.Context, id uuid.UUID, status int, message string, data []byte, completedAt time.Time) error
}

type Service struct {
	repository Repository
	tx         TransactionRunner
}

func NewService(repository Repository, tx TransactionRunner) *Service {
	return &Service{repository: repository, tx: tx}
}

func (s *Service) Execute(ctx context.Context, actor middleware.Principal, req Request, fn func(ctx context.Context) (any, error)) (Result, error) {
	key, err := normalizeKey(req.Key)
	if err != nil {
		return Result{}, err
	}
	hash, err := HashPayload(req.Method, req.Path, req.Payload)
	if err != nil {
		return Result{}, err
	}

	var result Result
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		now := time.Now().UTC()
		record := Record{
			ID:          uuid.New(),
			FarmID:      actor.FarmID,
			ActorID:     actor.UserID,
			RequestKey:  key,
			Method:      req.Method,
			Path:        req.Path,
			PayloadHash: hash,
			CreatedAt:   now,
		}
		reserved, err := s.repository.Reserve(ctx, record)
		if err != nil {
			return err
		}
		if !reserved {
			existing, err := s.repository.GetForUpdate(ctx, actor.FarmID, actor.UserID, key)
			if err != nil {
				return err
			}
			if existing.Method != req.Method || existing.Path != req.Path || existing.PayloadHash != hash {
				return apperrors.New(409, "IDEMPOTENCY_CONFLICT", "Idempotency key was reused with a different payload", apperrors.ErrConflict)
			}
			if existing.CompletedAt == nil || existing.ResponseStatus == nil || existing.ResponseMessage == nil {
				return apperrors.New(409, "IDEMPOTENCY_CONFLICT", "Idempotency key is already in progress", apperrors.ErrConflict)
			}
			result = Result{
				Status:  *existing.ResponseStatus,
				Message: *existing.ResponseMessage,
				Data:    existing.ResponseData,
				Replay:  true,
			}
			return nil
		}

		data, err := fn(ctx)
		if err != nil {
			return err
		}
		raw, err := json.Marshal(data)
		if err != nil {
			return err
		}
		if err := s.repository.Complete(ctx, record.ID, req.Status, req.Message, raw, time.Now().UTC()); err != nil {
			return err
		}
		result = Result{Status: req.Status, Message: req.Message, Data: raw}
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	return result, nil
}

func HashPayload(method, path string, payload any) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(strings.ToUpper(method) + "\n" + path + "\n" + string(raw)))
	return hex.EncodeToString(sum[:]), nil
}

func normalizeKey(value string) (string, error) {
	key := strings.TrimSpace(value)
	if key == "" {
		return "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "Idempotency-Key",
			Message: "Idempotency-Key is required",
		}})
	}
	if len(key) < MinKeyLength || len(key) > MaxKeyLength {
		return "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "Idempotency-Key",
			Message: "Idempotency-Key must be between 8 and 120 characters",
		}})
	}
	return key, nil
}
