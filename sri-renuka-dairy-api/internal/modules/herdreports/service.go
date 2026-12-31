package herdreports

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/platform/storage"
	"sri-renuka-dairy-api/internal/shared/actors"
	"sri-renuka-dairy-api/internal/shared/constants"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
	"sri-renuka-dairy-api/internal/shared/pagination"
)

type TransactionRunner interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type Service struct {
	repository    *PostgresRepository
	audit         *audit.Service
	tx            TransactionRunner
	store         storage.Store
	maxUploadSize int64
	actors        *actors.Directory
}

func NewService(repository *PostgresRepository, auditService *audit.Service, tx TransactionRunner, store storage.Store, maxUploadBytes int64, directory *actors.Directory) *Service {
	if maxUploadBytes <= 0 {
		maxUploadBytes = 10 << 20
	}
	return &Service{repository: repository, audit: auditService, tx: tx, store: store, maxUploadSize: maxUploadBytes, actors: directory}
}

func (s *Service) List(ctx context.Context, actor middleware.Principal, kind string, params pagination.Params) ([]Report, pagination.Meta, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator && actor.Role != constants.RoleWorker {
		return nil, pagination.Meta{}, apperrors.ErrPermissionDenied
	}
	normalized := strings.ToUpper(strings.TrimSpace(kind))
	if normalized != "" && normalized != "INCIDENT" && normalized != "BIRTH" && normalized != "DEATH" {
		return nil, pagination.Meta{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "kind",
			Message: "kind must be INCIDENT, BIRTH, or DEATH",
		}})
	}
	items, total, err := s.repository.List(ctx, actor.FarmID, normalized, params)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	if err := s.attach(ctx, items); err != nil {
		return nil, pagination.Meta{}, err
	}
	return items, pagination.NewMeta(params, total), nil
}

func (s *Service) Get(ctx context.Context, actor middleware.Principal, reportID uuid.UUID) (Report, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator && actor.Role != constants.RoleWorker {
		return Report{}, apperrors.ErrPermissionDenied
	}
	item, err := s.repository.Get(ctx, actor.FarmID, reportID)
	if err != nil {
		return Report{}, err
	}
	items := []Report{item}
	if err := s.attach(ctx, items); err != nil {
		return Report{}, err
	}
	return items[0], nil
}

func (s *Service) Image(ctx context.Context, actor middleware.Principal, reportID uuid.UUID) (Report, storage.Object, error) {
	item, err := s.Get(ctx, actor, reportID)
	if err != nil {
		return Report{}, storage.Object{}, err
	}
	object, err := s.store.Get(ctx, item.ImageKey)
	if err != nil {
		return Report{}, storage.Object{}, ErrReportNotFound
	}
	object.ContentType = item.ImageContentType
	return item, object, nil
}

func (s *Service) Create(ctx context.Context, actor middleware.Principal, input CreateInput, requestID string) (Report, error) {
	if actor.Role != constants.RoleAdmin && actor.Role != constants.RoleOperator && actor.Role != constants.RoleWorker {
		return Report{}, apperrors.ErrPermissionDenied
	}
	kind := strings.ToUpper(strings.TrimSpace(input.Kind))
	if kind != "INCIDENT" && kind != "BIRTH" && kind != "DEATH" {
		return Report{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "kind",
			Message: "Choose incident, birth, or death",
		}})
	}
	notes := strings.TrimSpace(input.Notes)
	if len(notes) < 3 || len(notes) > 500 {
		return Report{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "notes",
			Message: "Enter a short note about what happened",
		}})
	}
	if int64(len(input.Image)) == 0 {
		return Report{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "image",
			Message: "Attach a photo with this report",
		}})
	}
	if int64(len(input.Image)) > s.maxUploadSize {
		return Report{}, apperrors.New(413, "PAYLOAD_TOO_LARGE", "The photo is larger than 10 MB", apperrors.ErrValidation)
	}
	contentType, extension, err := DetectImage(input.Image)
	if err != nil {
		return Report{}, err
	}
	animalID, err := uuid.Parse(strings.TrimSpace(input.AnimalID))
	if err != nil {
		return Report{}, ErrAnimalNotFound
	}
	animal, err := s.repository.GetAnimal(ctx, actor.FarmID, animalID)
	if err != nil {
		return Report{}, err
	}
	if animal.Status == "DRAFT" || animal.Status == "EXITED" {
		return Report{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "animal_id",
			Message: "This animal cannot take a new report",
		}})
	}
	var calfID *uuid.UUID
	if kind == "BIRTH" {
		mother, calf, err := s.resolveBirthAnimals(ctx, actor.FarmID, animal, input.CalfID)
		if err != nil {
			return Report{}, err
		}
		animal = mother
		calfID = calf
	} else if strings.TrimSpace(input.CalfID) != "" {
		return Report{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "calf_id",
			Message: "Calf applies only to birth reports",
		}})
	}
	if kind == "DEATH" && animal.Status == "DEAD" {
		return Report{}, apperrors.New(409, "CONFLICT", "This animal is already recorded as dead", apperrors.ErrConflict)
	}

	var temperatureC *string
	if kind == "INCIDENT" {
		parsed, err := ParseTemperatureC(input.TemperatureC)
		if err != nil {
			return Report{}, err
		}
		temperatureC = &parsed
	} else if strings.TrimSpace(input.TemperatureC) != "" {
		return Report{}, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "temperature_c",
			Message: "Temperature applies only to health issue reports",
		}})
	}

	now := time.Now().UTC()
	reportID := uuid.New()
	imageKey := "herd-reports/" + actor.FarmID.String() + "/" + reportID.String() + extension
	if err := s.store.Put(ctx, imageKey, bytes.NewReader(input.Image), contentType, int64(len(input.Image))); err != nil {
		return Report{}, err
	}

	item := Report{
		ID:               reportID,
		FarmID:           actor.FarmID,
		AnimalID:         animal.ID,
		AnimalNo:         animal.AnimalNo,
		AnimalName:       animal.Name,
		CalfID:           calfID,
		Kind:             kind,
		Notes:            notes,
		TemperatureC:     temperatureC,
		FarmDate:         farmToday(),
		ImageKey:         imageKey,
		ImageContentType: contentType,
		ImageSizeBytes:   len(input.Image),
		ReportedBy:       actor.UserID,
		ReportedAt:       now,
		CreatedAt:        now,
		Version:          1,
	}

	nextStatus := animal.Status
	if kind == "INCIDENT" && animal.Status == "ACTIVE" {
		nextStatus = "REPORTED"
	}
	if kind == "DEATH" {
		nextStatus = "DEAD"
	}

	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.repository.Create(ctx, item); err != nil {
			return err
		}
		if nextStatus != animal.Status {
			if err := s.repository.UpdateAnimalStatus(ctx, actor.FarmID, animal.ID, actor.UserID, nextStatus, animal.Version); err != nil {
				return err
			}
		}
		return s.audit.Record(ctx, audit.RecordInput{
			FarmID:       &actor.FarmID,
			UserID:       &actor.UserID,
			Module:       "herd_reports",
			Action:       "submit_herd_report",
			ResourceType: "herd_report",
			ResourceID:   &item.ID,
			UpdatedValues: map[string]any{
				"animal_no":     item.AnimalNo,
				"kind":          item.Kind,
				"farm_date":     item.FarmDate.Format("2006-01-02"),
				"status":        nextStatus,
				"temperature_c": item.TemperatureC,
			},
			RequestID: requestID,
		})
	})
	if err != nil {
		_ = s.store.Delete(ctx, imageKey)
		return Report{}, err
	}
	return s.Get(ctx, actor, item.ID)
}

func (s *Service) resolveBirthAnimals(ctx context.Context, farmID uuid.UUID, selected AnimalRef, calfIDRaw string) (AnimalRef, *uuid.UUID, error) {
	mother := selected
	var calfID *uuid.UUID
	if selected.DamID != nil {
		dam, err := s.repository.GetAnimal(ctx, farmID, *selected.DamID)
		if err != nil {
			return AnimalRef{}, nil, err
		}
		mother = dam
		id := selected.ID
		calfID = &id
	}
	if mother.Sex != "FEMALE" {
		return AnimalRef{}, nil, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "animal_id",
			Message: "Birth is reported against the mother",
		}})
	}
	if mother.Status == "DRAFT" || mother.Status == "EXITED" {
		return AnimalRef{}, nil, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "animal_id",
			Message: "This animal cannot take a new report",
		}})
	}
	if strings.TrimSpace(calfIDRaw) == "" {
		return mother, calfID, nil
	}
	parsed, err := uuid.Parse(strings.TrimSpace(calfIDRaw))
	if err != nil {
		return AnimalRef{}, nil, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "calf_id",
			Message: "calf_id is invalid",
		}})
	}
	calf, err := s.repository.GetAnimal(ctx, farmID, parsed)
	if err != nil {
		return AnimalRef{}, nil, err
	}
	if calf.DamID == nil || *calf.DamID != mother.ID {
		return AnimalRef{}, nil, apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "calf_id",
			Message: "Choose a calf associated with this mother",
		}})
	}
	return mother, &parsed, nil
}

func (s *Service) attach(ctx context.Context, items []Report) error {
	ids := make([]uuid.UUID, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ReportedBy)
	}
	found, err := s.actors.Load(ctx, ids)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].ReportedByUser = actors.Lookup(found, items[i].ReportedBy)
	}
	return nil
}

func HashImage(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func farmToday() time.Time {
	location, err := time.LoadLocation(constants.BusinessTimezone)
	if err != nil {
		location = time.FixedZone("IST", 5*60*60+30*60)
	}
	now := time.Now().In(location)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}
