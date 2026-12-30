package dailyactivity

type CreateEntryRequest struct {
	AnimalID           string `json:"animal_id" validate:"required,uuid"`
	Session            string `json:"session" validate:"required"`
	MilkQuantityLitres string `json:"milk_quantity_litres" validate:"omitempty"`
	FatPercent         string `json:"fat_percent" validate:"omitempty"`
	TemperatureC       string `json:"temperature_c" validate:"omitempty"`
	WeightKg           string `json:"weight_kg" validate:"omitempty"`
	FeedIntake         string `json:"feed_intake" validate:"required,oneof=NORMAL LESS_THAN_USUAL NOT_EATING NOT_OBSERVED"`
	WaterIntake        string `json:"water_intake" validate:"required,oneof=NORMAL LESS_THAN_USUAL EXCESSIVE NOT_OBSERVED"`
	Behaviour          string `json:"behaviour" validate:"required,oneof=NORMAL UNUSUAL WEAK RESTLESS OTHER"`
	AbnormalObserved   bool   `json:"abnormal_observed"`
	AbnormalNotes      string `json:"abnormal_notes" validate:"omitempty,max=500"`
	Remarks            string `json:"remarks" validate:"omitempty,max=500"`
}
