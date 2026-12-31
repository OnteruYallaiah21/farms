package health

import "time"

type HoldResponse struct {
	ID              string  `json:"id"`
	AnimalID        string  `json:"animal_id"`
	AnimalNo        string  `json:"animal_no"`
	AnimalName      *string `json:"animal_name,omitempty"`
	RestrictionKind string  `json:"restriction_kind"`
	Reason          string  `json:"reason"`
	Status          string  `json:"status"`
	StartedAt       string  `json:"started_at"`
	ReleasedAt      *string `json:"released_at,omitempty"`
	ReleaseEvidence *string `json:"release_evidence,omitempty"`
	CreatedByName   string  `json:"created_by_name"`
	ReleasedByName  *string `json:"released_by_name,omitempty"`
	CreatedAt       string  `json:"created_at"`
	Version         int     `json:"version"`
}

type TreatmentResponse struct {
	ID              string  `json:"id"`
	AnimalID        string  `json:"animal_id"`
	AnimalNo        string  `json:"animal_no"`
	AnimalName      *string `json:"animal_name,omitempty"`
	Medicine        string  `json:"medicine"`
	Dose            string  `json:"dose"`
	Unit            string  `json:"unit"`
	AdministeredAt  string  `json:"administered_at"`
	WithdrawalUntil *string `json:"withdrawal_until,omitempty"`
	Notes           *string `json:"notes,omitempty"`
	RecordedByName  string  `json:"recorded_by_name"`
	CreatedAt       string  `json:"created_at"`
	Version         int     `json:"version"`
}

func formatTime(value time.Time) string {
	return value.UTC().Format(time.RFC3339)
}

func optionalTime(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := formatTime(*value)
	return &formatted
}

func ToHoldResponse(item Hold) HoldResponse {
	return HoldResponse{
		ID:              item.ID.String(),
		AnimalID:        item.AnimalID.String(),
		AnimalNo:        item.AnimalNo,
		AnimalName:      item.AnimalName,
		RestrictionKind: item.RestrictionKind,
		Reason:          item.Reason,
		Status:          item.Status,
		StartedAt:       formatTime(item.StartedAt),
		ReleasedAt:      optionalTime(item.ReleasedAt),
		ReleaseEvidence: item.ReleaseEvidence,
		CreatedByName:   item.CreatedByName,
		ReleasedByName:  item.ReleasedByName,
		CreatedAt:       formatTime(item.CreatedAt),
		Version:         item.Version,
	}
}

func ToTreatmentResponse(item Treatment) TreatmentResponse {
	return TreatmentResponse{
		ID:              item.ID.String(),
		AnimalID:        item.AnimalID.String(),
		AnimalNo:        item.AnimalNo,
		AnimalName:      item.AnimalName,
		Medicine:        item.Medicine,
		Dose:            item.Dose,
		Unit:            item.Unit,
		AdministeredAt:  formatTime(item.AdministeredAt),
		WithdrawalUntil: optionalTime(item.WithdrawalUntil),
		Notes:           item.Notes,
		RecordedByName:  item.RecordedByName,
		CreatedAt:       formatTime(item.CreatedAt),
		Version:         item.Version,
	}
}
