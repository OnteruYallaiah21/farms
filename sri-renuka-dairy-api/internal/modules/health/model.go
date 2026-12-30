package health

import (
	"time"

	"github.com/google/uuid"
)

type Hold struct {
	ID               uuid.UUID
	FarmID           uuid.UUID
	AnimalID         uuid.UUID
	AnimalNo         string
	AnimalName       *string
	RestrictionKind  string
	Reason           string
	Status           string
	StartedAt        time.Time
	ReleasedAt       *time.Time
	ReleaseEvidence  *string
	CreatedBy        uuid.UUID
	CreatedByName    string
	ReleasedBy       *uuid.UUID
	ReleasedByName   *string
	CreatedAt        time.Time
	Version          int
}

type Treatment struct {
	ID              uuid.UUID
	FarmID          uuid.UUID
	AnimalID        uuid.UUID
	AnimalNo        string
	AnimalName      *string
	Medicine        string
	Dose            string
	Unit            string
	AdministeredAt  time.Time
	WithdrawalUntil *time.Time
	Notes           *string
	RecordedBy      uuid.UUID
	RecordedByName  string
	CreatedAt       time.Time
	Version         int
}

type AnimalRef struct {
	ID               uuid.UUID
	AnimalNo         string
	Name             *string
	Status           string
	MilkEligibility  string
	Version          int
}

type ListHoldFilter struct {
	AnimalID *uuid.UUID
	Status   string
}