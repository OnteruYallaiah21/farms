package animals

import (
	"strings"
	"time"

	"sri-renuka-dairy-api/internal/shared/actors"
)

type ShedResponse struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Status string `json:"status"`
}

type AnimalResponse struct {
	ID              string           `json:"id"`
	AnimalNo        string           `json:"animal_no"`
	EarTag          *string          `json:"ear_tag,omitempty"`
	Name            *string          `json:"name,omitempty"`
	Species         string           `json:"species"`
	Sex             string           `json:"sex"`
	Breed           *string          `json:"breed,omitempty"`
	LifeStage       string           `json:"life_stage"`
	DOB             *string          `json:"dob,omitempty"`
	AgeYears        *int             `json:"age_years,omitempty"`
	AgeMonths       *int             `json:"age_months,omitempty"`
	AgeAsOf         *string          `json:"age_as_of,omitempty"`
	Origin          string           `json:"origin"`
	ArrivalDate     string           `json:"arrival_date"`
	DamID           *string          `json:"dam_id,omitempty"`
	ShedID          string           `json:"shed_id"`
	ShedName        string           `json:"shed_name"`
	Colour          *string          `json:"colour,omitempty"`
	Marks           *string          `json:"marks,omitempty"`
	InitialWeightKg *string          `json:"initial_weight_kg,omitempty"`
	MilkEligibility string           `json:"milk_eligibility"`
	Status          string           `json:"status"`
	CreatedBy       *actors.Response `json:"created_by,omitempty"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       *time.Time       `json:"updated_at,omitempty"`
	Version         int              `json:"version"`
}

type PurchaseCostResponse struct {
	Type      string  `json:"type"`
	Payee     *string `json:"payee,omitempty"`
	AmountINR string  `json:"amount_inr"`
}

type PurchasePaymentResponse struct {
	ID        string  `json:"id"`
	Payee     *string `json:"payee,omitempty"`
	AmountINR string  `json:"amount_inr"`
	Method    string  `json:"method"`
	Reference *string `json:"reference,omitempty"`
	PaidAt    string  `json:"paid_at"`
}

type PurchaseAttachmentResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	MediaType string `json:"media_type"`
	Size      int64  `json:"size_bytes"`
}

type PurchaseResponse struct {
	ID            string                       `json:"id"`
	AnimalID      string                       `json:"animal_id"`
	SellerName    string                       `json:"seller_name"`
	SellerPhone   *string                      `json:"seller_phone,omitempty"`
	SellerVillage *string                      `json:"seller_village,omitempty"`
	PurchaseDate  string                       `json:"purchase_date"`
	PriceINR      string                       `json:"price_inr"`
	InvoiceNo     *string                      `json:"invoice_no,omitempty"`
	ExtraCosts    []PurchaseCostResponse       `json:"extra_costs"`
	Payments      []PurchasePaymentResponse    `json:"payments"`
	Attachments   []PurchaseAttachmentResponse `json:"attachments,omitempty"`
	Version       int                          `json:"version"`
}

func dateString(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.Format("2006-01-02")
	return &formatted
}

func ToShedResponse(shed Shed) ShedResponse {
	return ShedResponse{ID: shed.ID.String(), Name: shed.Name, Kind: shed.Kind, Status: shed.Status}
}

func ToAnimalResponse(animal Animal) AnimalResponse {
	var damID *string
	if animal.DamID != nil {
		value := animal.DamID.String()
		damID = &value
	}
	return AnimalResponse{
		ID:              animal.ID.String(),
		AnimalNo:        animal.AnimalNo,
		EarTag:          animal.EarTag,
		Name:            animal.Name,
		Species:         animal.Species,
		Sex:             animal.Sex,
		Breed:           animal.Breed,
		LifeStage:       animal.LifeStage,
		DOB:             dateString(animal.DOB),
		AgeYears:        animal.AgeYears,
		AgeMonths:       animal.AgeMonths,
		AgeAsOf:         dateString(animal.AgeAsOf),
		Origin:          animal.Origin,
		ArrivalDate:     animal.ArrivalDate.Format("2006-01-02"),
		DamID:           damID,
		ShedID:          animal.ShedID.String(),
		ShedName:        animal.ShedName,
		Colour:          animal.Colour,
		Marks:           animal.Marks,
		InitialWeightKg: animal.InitialWeightKg,
		MilkEligibility: animal.MilkEligibility,
		Status:          animal.Status,
		CreatedBy:       actors.ToResponse(animal.CreatedByUser),
		CreatedAt:       animal.CreatedAt.UTC(),
		UpdatedAt:       animal.UpdatedAt,
		Version:         animal.Version,
	}
}

type ChangeRequestResponse struct {
	ID              string                `json:"id"`
	AnimalID        string                `json:"animal_id"`
	AnimalNo        string                `json:"animal_no"`
	Kind            string                `json:"kind"`
	Reason          string                `json:"reason"`
	CurrentSnapshot AnimalResponse        `json:"current_snapshot"`
	ProposedValue   ProposedAnimalDetails `json:"proposed_value"`
	Status          string                `json:"status"`
	RequestedBy     *actors.Response      `json:"requested_by,omitempty"`
	DecidedBy       *actors.Response      `json:"decided_by,omitempty"`
	DecisionComment *string               `json:"decision_comment,omitempty"`
	DecidedAt       *time.Time            `json:"decided_at,omitempty"`
	CreatedAt       time.Time             `json:"created_at"`
	Version         int                   `json:"version"`
}

func ToChangeRequestResponse(item ChangeRequest) ChangeRequestResponse {
	return ChangeRequestResponse{
		ID:              item.ID.String(),
		AnimalID:        item.AnimalID.String(),
		AnimalNo:        item.AnimalNo,
		Kind:            item.Kind,
		Reason:          item.Reason,
		CurrentSnapshot: item.CurrentSnapshot,
		ProposedValue:   item.ProposedValue,
		Status:          item.Status,
		RequestedBy:     actors.ToResponse(item.RequestedByUser),
		DecidedBy:       actors.ToResponse(item.DecidedByUser),
		DecisionComment: item.DecisionComment,
		DecidedAt:       item.DecidedAt,
		CreatedAt:       item.CreatedAt.UTC(),
		Version:         item.Version,
	}
}

func ToPurchaseResponse(purchase Purchase, attachments []PurchaseAttachment) PurchaseResponse {
	costs := make([]PurchaseCostResponse, 0, len(purchase.Costs))
	for _, cost := range purchase.Costs {
		costs = append(costs, PurchaseCostResponse{Type: cost.Type, Payee: cost.Payee, AmountINR: cost.AmountINR})
	}
	payments := make([]PurchasePaymentResponse, 0, len(purchase.Payments))
	for _, payment := range purchase.Payments {
		payments = append(payments, PurchasePaymentResponse{
			ID:        payment.ID.String(),
			Payee:     payment.Payee,
			AmountINR: payment.AmountINR,
			Method:    payment.Method,
			Reference: payment.Reference,
			PaidAt:    payment.PaidAt.UTC().Format(time.RFC3339),
		})
	}
	files := make([]PurchaseAttachmentResponse, 0, len(attachments))
	for _, file := range attachments {
		name := "bill"
		if file.OriginalName != nil && strings.TrimSpace(*file.OriginalName) != "" {
			name = *file.OriginalName
		}
		files = append(files, PurchaseAttachmentResponse{
			ID:        file.ID.String(),
			Name:      name,
			MediaType: file.MediaType,
			Size:      file.SizeBytes,
		})
	}
	return PurchaseResponse{
		ID:            purchase.ID.String(),
		AnimalID:      purchase.AnimalID.String(),
		SellerName:    purchase.SellerName,
		SellerPhone:   purchase.SellerPhone,
		SellerVillage: purchase.SellerVillage,
		PurchaseDate:  purchase.PurchaseDate.Format("2006-01-02"),
		PriceINR:      purchase.PriceINR,
		InvoiceNo:     purchase.InvoiceNo,
		ExtraCosts:    costs,
		Payments:      payments,
		Attachments:   files,
		Version:       purchase.Version,
	}
}

type HistoryRelatedAnimalResponse struct {
	ID       string  `json:"id"`
	AnimalNo string  `json:"animal_no"`
	Name     *string `json:"name,omitempty"`
}

type HistoryEventResponse struct {
	Kind          string                        `json:"kind"`
	Title         string                        `json:"title"`
	Detail        string                        `json:"detail"`
	FarmDate      *string                       `json:"farm_date,omitempty"`
	OccurredAt    string                        `json:"occurred_at"`
	Actor         *actors.Response              `json:"actor,omitempty"`
	RelatedAnimal *HistoryRelatedAnimalResponse `json:"related_animal,omitempty"`
}

type AnimalHistorySummaryResponse struct {
	BirthReports    int `json:"birth_reports"`
	DeathReports    int `json:"death_reports"`
	IncidentReports int `json:"incident_reports"`
	MilkRecords     int `json:"milk_records"`
	FeedRecords     int `json:"feed_records"`
}

type AnimalHistoryResponse struct {
	Animal  AnimalResponse               `json:"animal"`
	Summary AnimalHistorySummaryResponse `json:"summary"`
	Events  []HistoryEventResponse       `json:"events"`
}

func ToHistoryResponse(history AnimalHistory) AnimalHistoryResponse {
	events := make([]HistoryEventResponse, 0, len(history.Events))
	for _, event := range history.Events {
		item := HistoryEventResponse{
			Kind:       event.Kind,
			Title:      event.Title,
			Detail:     event.Detail,
			OccurredAt: event.OccurredAt.UTC().Format(time.RFC3339),
		}
		if event.FarmDate != nil {
			formatted := event.FarmDate.Format("2006-01-02")
			item.FarmDate = &formatted
		}
		item.Actor = actors.ToResponse(event.Actor)
		if event.RelatedAnimal != nil {
			item.RelatedAnimal = &HistoryRelatedAnimalResponse{
				ID:       event.RelatedAnimal.ID.String(),
				AnimalNo: event.RelatedAnimal.AnimalNo,
				Name:     event.RelatedAnimal.Name,
			}
		}
		events = append(events, item)
	}
	return AnimalHistoryResponse{
		Animal: ToAnimalResponse(history.Animal),
		Summary: AnimalHistorySummaryResponse{
			BirthReports:    history.Summary.BirthReports,
			DeathReports:    history.Summary.DeathReports,
			IncidentReports: history.Summary.IncidentReports,
			MilkRecords:     history.Summary.MilkRecords,
			FeedRecords:     history.Summary.FeedRecords,
		},
		Events: events,
	}
}
