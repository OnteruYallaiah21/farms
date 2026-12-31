package reports

type ArrivalSummary struct {
	ID              string  `json:"id"`
	AnimalNo        string  `json:"animal_no"`
	Name            *string `json:"name,omitempty"`
	Species         string  `json:"species"`
	Sex             string  `json:"sex"`
	ArrivalDate     string  `json:"arrival_date"`
	Status          string  `json:"status"`
	MilkEligibility string  `json:"milk_eligibility"`
}

type Overview struct {
	AnimalsTotal      int              `json:"animals_total"`
	ActiveAnimals     int              `json:"active_animals"`
	DraftAnimals      int              `json:"draft_animals"`
	FemaleAnimals     int              `json:"female_animals"`
	MaleAnimals       int              `json:"male_animals"`
	BuffaloAnimals    int              `json:"buffalo_animals"`
	CattleAnimals     int              `json:"cattle_animals"`
	MilkingAnimals    int              `json:"milking_animals"`
	NonMilkingAnimals int              `json:"non_milking_animals"`
	CalfAnimals       int              `json:"calf_animals"`
	GrowingAnimals    int              `json:"growing_animals"`
	AdultAnimals      int              `json:"adult_animals"`
	ArrivedToday      int              `json:"arrived_today"`
	MilkTodayLitres   string           `json:"milk_today_litres"`
	MilkTodayEntries  int              `json:"milk_today_entries"`
	FarmDate          string           `json:"farm_date"`
	RecentArrivals    []ArrivalSummary `json:"recent_arrivals"`
	ByOrigin          map[string]int   `json:"by_origin"`
	ByLifeStage       map[string]int   `json:"by_life_stage"`
	BySpecies         map[string]int   `json:"by_species"`
	PurchaseCount     int              `json:"purchase_count,omitempty"`
	PurchaseTotalINR  string           `json:"purchase_total_inr,omitempty"`
	PaidTotalINR      string           `json:"paid_total_inr,omitempty"`
	UnpaidTotalINR    string           `json:"unpaid_total_inr,omitempty"`
}

type DayMilkPoint struct {
	Date    string `json:"date"`
	Litres  string `json:"litres"`
	Entries int    `json:"entries"`
}

type MonthAnalytics struct {
	Month       string `json:"month"`
	MonthStart  string `json:"month_start"`
	MonthEnd    string `json:"month_end"`
	MilkLitres  string `json:"milk_litres"`
	MilkEntries int    `json:"milk_entries"`
	SalesINR    string `json:"sales_inr"`
	ExpensesINR string `json:"expenses_inr"`
}

type Analytics struct {
	FarmDate            string            `json:"farm_date"`
	RangeStart          string            `json:"range_start"`
	RangeEnd            string            `json:"range_end"`
	Months              []MonthAnalytics  `json:"months"`
	DailyMilk           []DayMilkPoint    `json:"daily_milk"`
	ExpenseByCategory   map[string]string `json:"expense_by_category"`
	BillsByStatus       map[string]int    `json:"bills_by_status"`
	FinancialByCategory map[string]string `json:"financial_by_category"`
}

type MilkYieldBucket struct {
	Label   string `json:"label"`
	Date    string `json:"date,omitempty"`
	Litres  string `json:"litres"`
	Entries int    `json:"entries"`
}

type MilkYield struct {
	Period       string            `json:"period"`
	AnchorDate   string            `json:"anchor_date"`
	RangeStart   string            `json:"range_start"`
	RangeEnd     string            `json:"range_end"`
	TotalLitres  string            `json:"total_litres"`
	TotalEntries int               `json:"total_entries"`
	Buckets      []MilkYieldBucket `json:"buckets"`
}

type FeedYieldBucket struct {
	Label     string `json:"label"`
	Date      string `json:"date,omitempty"`
	Kilograms string `json:"kilograms"`
	Entries   int    `json:"entries"`
}

type FeedYield struct {
	Period       string            `json:"period"`
	AnchorDate   string            `json:"anchor_date"`
	RangeStart   string            `json:"range_start"`
	RangeEnd     string            `json:"range_end"`
	TotalKg      string            `json:"total_kg"`
	TotalEntries int               `json:"total_entries"`
	Buckets      []FeedYieldBucket `json:"buckets"`
}
