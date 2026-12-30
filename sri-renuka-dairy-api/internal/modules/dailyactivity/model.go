package dailyactivity

import (
	"time"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/actors"
)

type Entry struct {
	ID                 uuid.UUID
	FarmID             uuid.UUID
	AnimalID           uuid.UUID
	AnimalNo           string
	AnimalName         *string
	FarmDate           time.Time
	Session            string
	MilkQuantityLitres *string
	FatPercent         *string
	TemperatureC       *string
	WeightKg           *string
	FeedIntake         string
	WaterIntake        string
	Behaviour          string
	AbnormalObserved   bool
	AbnormalNotes      *string
	Remarks            *string
	Status             string
	RecordedBy         uuid.UUID
	RecordedByUser     *actors.Info
	RecordedAt         time.Time
	CreatedAt          time.Time
	Version            int
}
