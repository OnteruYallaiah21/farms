package dailyactivity

import (
	"time"

	"sri-renuka-dairy-api/internal/shared/actors"
)

type EntryResponse struct {
	ID                 string           `json:"id"`
	AnimalID           string           `json:"animal_id"`
	AnimalNo           string           `json:"animal_no"`
	AnimalName         *string          `json:"animal_name,omitempty"`
	FarmDate           string           `json:"farm_date"`
	Session            string           `json:"session"`
	MilkQuantityLitres *string          `json:"milk_quantity_litres,omitempty"`
	FatPercent         *string          `json:"fat_percent,omitempty"`
	TemperatureC       *string          `json:"temperature_c,omitempty"`
	WeightKg           *string          `json:"weight_kg,omitempty"`
	FeedIntake         string           `json:"feed_intake"`
	WaterIntake        string           `json:"water_intake"`
	Behaviour          string           `json:"behaviour"`
	AbnormalObserved   bool             `json:"abnormal_observed"`
	AbnormalNotes      *string          `json:"abnormal_notes,omitempty"`
	Remarks            *string          `json:"remarks,omitempty"`
	Status             string           `json:"status"`
	RecordedBy         *actors.Response `json:"recorded_by,omitempty"`
	RecordedAt         time.Time        `json:"recorded_at"`
	CreatedAt          time.Time        `json:"created_at"`
	Version            int              `json:"version"`
}

func ToResponse(entry Entry) EntryResponse {
	return EntryResponse{
		ID:                 entry.ID.String(),
		AnimalID:           entry.AnimalID.String(),
		AnimalNo:           entry.AnimalNo,
		AnimalName:         entry.AnimalName,
		FarmDate:           entry.FarmDate.Format("2006-01-02"),
		Session:            entry.Session,
		MilkQuantityLitres: entry.MilkQuantityLitres,
		FatPercent:         entry.FatPercent,
		TemperatureC:       entry.TemperatureC,
		WeightKg:           entry.WeightKg,
		FeedIntake:         entry.FeedIntake,
		WaterIntake:        entry.WaterIntake,
		Behaviour:          entry.Behaviour,
		AbnormalObserved:   entry.AbnormalObserved,
		AbnormalNotes:      entry.AbnormalNotes,
		Remarks:            entry.Remarks,
		Status:             entry.Status,
		RecordedBy:         actors.ToResponse(entry.RecordedByUser),
		RecordedAt:         entry.RecordedAt,
		CreatedAt:          entry.CreatedAt,
		Version:            entry.Version,
	}
}
