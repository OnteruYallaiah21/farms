package audit

import (
	"time"

	"github.com/google/uuid"
)

type Entry struct {
	ID             uuid.UUID
	FarmID         *uuid.UUID
	UserID         *uuid.UUID
	Module         string
	Action         string
	ResourceType   string
	ResourceID     *uuid.UUID
	PreviousValues []byte
	UpdatedValues  []byte
	Reason         *string
	RequestID      *string
	CreatedAt      time.Time
}

type RecordInput struct {
	FarmID         *uuid.UUID
	UserID         *uuid.UUID
	Module         string
	Action         string
	ResourceType   string
	ResourceID     *uuid.UUID
	PreviousValues any
	UpdatedValues  any
	Reason         string
	RequestID      string
}
