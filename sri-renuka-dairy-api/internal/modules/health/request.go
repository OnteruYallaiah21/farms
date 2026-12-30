package health

type CreateHoldRequest struct {
	AnimalID          string `json:"animal_id" validate:"required,uuid"`
	RestrictionKind   string `json:"restriction_kind" validate:"required,oneof=MILK MOVEMENT GENERAL"`
	Reason            string `json:"reason" validate:"required,min=3,max=500"`
	StartedAt         string `json:"started_at" validate:"omitempty"`
}

type ReleaseHoldRequest struct {
	Evidence    string `json:"evidence" validate:"required,min=3,max=500"`
	ReleasedAt  string `json:"released_at" validate:"omitempty"`
}

type CreateTreatmentRequest struct {
	AnimalID         string `json:"animal_id" validate:"required,uuid"`
	Medicine         string `json:"medicine" validate:"required,min=2,max=200"`
	Dose             string `json:"dose" validate:"required"`
	Unit             string `json:"unit" validate:"required,min=1,max=40"`
	AdministeredAt   string `json:"administered_at" validate:"omitempty"`
	WithdrawalUntil  string `json:"withdrawal_until" validate:"omitempty"`
	Notes            string `json:"notes" validate:"omitempty,max=500"`
}