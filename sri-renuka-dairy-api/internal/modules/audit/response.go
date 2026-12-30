package audit

import (
	"encoding/json"
	"time"
)

type EntryResponse struct {
	ID             string          `json:"id"`
	FarmID         *string         `json:"farm_id,omitempty"`
	UserID         *string         `json:"user_id,omitempty"`
	Module         string          `json:"module"`
	Action         string          `json:"action"`
	ResourceType   string          `json:"resource_type"`
	ResourceID     *string         `json:"resource_id,omitempty"`
	PreviousValues json.RawMessage `json:"previous_values,omitempty"`
	UpdatedValues  json.RawMessage `json:"updated_values,omitempty"`
	Reason         *string         `json:"reason,omitempty"`
	RequestID      *string         `json:"request_id,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
}

func ToResponse(entry Entry) EntryResponse {
	resp := EntryResponse{
		ID:             entry.ID.String(),
		Module:         entry.Module,
		Action:         entry.Action,
		ResourceType:   entry.ResourceType,
		PreviousValues: entry.PreviousValues,
		UpdatedValues:  entry.UpdatedValues,
		Reason:         entry.Reason,
		RequestID:      entry.RequestID,
		CreatedAt:      entry.CreatedAt.UTC(),
	}
	if entry.FarmID != nil {
		value := entry.FarmID.String()
		resp.FarmID = &value
	}
	if entry.UserID != nil {
		value := entry.UserID.String()
		resp.UserID = &value
	}
	if entry.ResourceID != nil {
		value := entry.ResourceID.String()
		resp.ResourceID = &value
	}
	return resp
}
