package idempotency

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	MinKeyLength = 8
	MaxKeyLength = 120
)

type Record struct {
	ID              uuid.UUID
	FarmID          uuid.UUID
	ActorID         uuid.UUID
	RequestKey      string
	Method          string
	Path            string
	PayloadHash     string
	ResponseStatus  *int
	ResponseMessage *string
	ResponseData    json.RawMessage
	CreatedAt       time.Time
	CompletedAt     *time.Time
}

type Result struct {
	Status  int
	Message string
	Data    json.RawMessage
	Replay  bool
}

type Request struct {
	FarmID  uuid.UUID
	ActorID uuid.UUID
	Key     string
	Method  string
	Path    string
	Payload any
	Status  int
	Message string
}
