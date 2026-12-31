package animals

type PurchaseCostRequest struct {
	Type      string `json:"type" validate:"required,oneof=TRANSPORT COMMISSION INSPECTION OTHER"`
	Payee     string `json:"payee" validate:"omitempty,max=200"`
	AmountINR string `json:"amount_inr" validate:"required"`
}

type RegisterPaymentRequest struct {
	Payee     string `json:"payee" validate:"omitempty,max=200"`
	AmountINR string `json:"amount_inr" validate:"required"`
	Method    string `json:"method" validate:"required,oneof=CASH UPI BANK"`
	Reference string `json:"reference" validate:"omitempty,max=80"`
	PaidAt    string `json:"paid_at" validate:"required"`
}

type RegisterPurchaseRequest struct {
	PurchaseDate  string                  `json:"purchase_date" validate:"required"`
	SellerName    string                  `json:"seller_name" validate:"required,min=2,max=200"`
	SellerPhone   string                  `json:"seller_phone" validate:"omitempty,max=40"`
	SellerVillage string                  `json:"seller_village" validate:"omitempty,max=200"`
	PriceINR      string                  `json:"price_inr" validate:"required"`
	InvoiceNo     string                  `json:"invoice_no" validate:"omitempty,max=80"`
	ExtraCosts    []PurchaseCostRequest   `json:"extra_costs" validate:"omitempty,dive"`
	Payment       *RegisterPaymentRequest `json:"payment"`
}

type RegisterAnimalRequest struct {
	AnimalNo        string                   `json:"animal_no" validate:"omitempty,max=50"`
	EarTag          string                   `json:"ear_tag" validate:"omitempty,max=80"`
	Name            string                   `json:"name" validate:"omitempty,max=120"`
	Species         string                   `json:"species" validate:"required,oneof=BUFFALO CATTLE"`
	Sex             string                   `json:"sex" validate:"required,oneof=FEMALE MALE"`
	Breed           string                   `json:"breed" validate:"omitempty,max=80"`
	LifeStage       string                   `json:"life_stage" validate:"required,oneof=CALF GROWING ADULT"`
	DOB             string                   `json:"dob" validate:"omitempty"`
	AgeYears        *int                     `json:"age_years" validate:"omitempty,min=0,max=40"`
	AgeMonths       *int                     `json:"age_months" validate:"omitempty,min=0,max=11"`
	AgeAsOf         string                   `json:"age_as_of" validate:"omitempty"`
	Origin          string                   `json:"origin" validate:"required,oneof=PURCHASED BORN_HERE OPENING_HERD"`
	ArrivalDate     string                   `json:"arrival_date" validate:"required"`
	DamID           string                   `json:"dam_id" validate:"omitempty,uuid"`
	ShedID          string                   `json:"shed_id" validate:"required,uuid"`
	Colour          string                   `json:"colour" validate:"omitempty,max=80"`
	Marks           string                   `json:"marks" validate:"omitempty,max=200"`
	InitialWeightKg string                   `json:"initial_weight_kg" validate:"omitempty"`
	MilkEligibility string                   `json:"milk_eligibility" validate:"omitempty,oneof=PENDING ELIGIBLE HELD"`
	Draft           bool                     `json:"draft"`
	Purchase        *RegisterPurchaseRequest `json:"purchase"`
}

type CreateChangeRequest struct {
	Kind          string                `json:"kind" validate:"omitempty,oneof=CORRECTION"`
	AnimalID      string                `json:"animal_id" validate:"required,uuid"`
	Reason        string                `json:"reason" validate:"required,min=3,max=500"`
	ProposedValue ProposedAnimalDetails `json:"proposed_value" validate:"required"`
}

type ChangeDecisionRequest struct {
	Decision        string `json:"decision" validate:"required,oneof=approve reject APPROVED REJECTED"`
	Comment         string `json:"comment" validate:"required,min=3,max=500"`
	ExpectedVersion int    `json:"expected_version" validate:"required,min=1"`
}

type UpdateAnimalStatusRequest struct {
	Status          string `json:"status" validate:"required,oneof=ACTIVE REPORTED DEAD"`
	Reason          string `json:"reason" validate:"required,min=3,max=500"`
	ExpectedVersion int    `json:"expected_version" validate:"required,min=1"`
}

type UpdateAnimalRequest struct {
	EarTag          string `json:"ear_tag" validate:"omitempty,max=80"`
	Name            string `json:"name" validate:"omitempty,max=120"`
	Species         string `json:"species" validate:"required,oneof=BUFFALO CATTLE"`
	Sex             string `json:"sex" validate:"required,oneof=FEMALE MALE"`
	Breed           string `json:"breed" validate:"omitempty,max=80"`
	LifeStage       string `json:"life_stage" validate:"required,oneof=CALF GROWING ADULT"`
	DOB             string `json:"dob" validate:"omitempty"`
	AgeYears        *int   `json:"age_years" validate:"omitempty,min=0,max=40"`
	AgeMonths       *int   `json:"age_months" validate:"omitempty,min=0,max=11"`
	ArrivalDate     string `json:"arrival_date" validate:"required"`
	ShedID          string `json:"shed_id" validate:"required,uuid"`
	Colour          string `json:"colour" validate:"omitempty,max=80"`
	Marks           string `json:"marks" validate:"omitempty,max=200"`
	InitialWeightKg string `json:"initial_weight_kg" validate:"omitempty"`
	MilkEligibility string `json:"milk_eligibility" validate:"omitempty,oneof=PENDING ELIGIBLE HELD"`
	DamID           string `json:"dam_id" validate:"omitempty,uuid"`
	Reason          string `json:"reason" validate:"required,min=3,max=500"`
	ExpectedVersion int    `json:"expected_version" validate:"omitempty,min=1"`
	Version         int    `json:"version" validate:"omitempty,min=1"`
}

func (req UpdateAnimalRequest) expectedVersion() int {
	if req.ExpectedVersion > 0 {
		return req.ExpectedVersion
	}
	return req.Version
}
