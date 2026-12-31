package herdreports

import (
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/actors"
)

type Report struct {
	ID               uuid.UUID
	FarmID           uuid.UUID
	AnimalID         uuid.UUID
	AnimalNo         string
	AnimalName       *string
	CalfID           *uuid.UUID
	CalfNo           *string
	CalfName         *string
	Kind             string
	Notes            string
	TemperatureC     *string
	FarmDate         time.Time
	ImageKey         string
	ImageContentType string
	ImageSizeBytes   int
	ReportedBy       uuid.UUID
	ReportedByUser   *actors.Info
	ReportedAt       time.Time
	CreatedAt        time.Time
	Version          int
}

type AnimalRef struct {
	ID        uuid.UUID
	AnimalNo  string
	Name      *string
	Sex       string
	Status    string
	LifeStage string
	DamID     *uuid.UUID
	Version   int
}

type CreateInput struct {
	Kind         string
	AnimalID     string
	CalfID       string
	Notes        string
	TemperatureC string
	Image        []byte
	ImageHash    string
	ImageSize    int
}

type ReportResponse struct {
	ID               string           `json:"id"`
	AnimalID         string           `json:"animal_id"`
	AnimalNo         string           `json:"animal_no"`
	AnimalName       *string          `json:"animal_name,omitempty"`
	CalfID           *string          `json:"calf_id,omitempty"`
	CalfNo           *string          `json:"calf_no,omitempty"`
	CalfName         *string          `json:"calf_name,omitempty"`
	Kind             string           `json:"kind"`
	Notes            string           `json:"notes"`
	TemperatureC     *string          `json:"temperature_c,omitempty"`
	FarmDate         string           `json:"farm_date"`
	ImageContentType string           `json:"image_content_type"`
	ImageSizeBytes   int              `json:"image_size_bytes"`
	ReportedBy       *actors.Response `json:"reported_by,omitempty"`
	ReportedAt       time.Time        `json:"reported_at"`
	CreatedAt        time.Time        `json:"created_at"`
	Version          int              `json:"version"`
}

func ToResponse(item Report) ReportResponse {
	var calfID *string
	if item.CalfID != nil {
		value := item.CalfID.String()
		calfID = &value
	}
	return ReportResponse{
		ID:               item.ID.String(),
		AnimalID:         item.AnimalID.String(),
		AnimalNo:         item.AnimalNo,
		AnimalName:       item.AnimalName,
		CalfID:           calfID,
		CalfNo:           item.CalfNo,
		CalfName:         item.CalfName,
		Kind:             item.Kind,
		Notes:            item.Notes,
		TemperatureC:     item.TemperatureC,
		FarmDate:         item.FarmDate.Format("2006-01-02"),
		ImageContentType: item.ImageContentType,
		ImageSizeBytes:   item.ImageSizeBytes,
		ReportedBy:       actors.ToResponse(item.ReportedByUser),
		ReportedAt:       item.ReportedAt.UTC(),
		CreatedAt:        item.CreatedAt.UTC(),
		Version:          item.Version,
	}
}
