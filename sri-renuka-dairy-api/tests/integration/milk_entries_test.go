package integration

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"sri-renuka-dairy-api/internal/modules/milk"
	"sri-renuka-dairy-api/tests/harness"
)

func TestAPI_DailyMilkSubmitLocksBuffaloRecord(t *testing.T) {
	server := harness.StartAPI(t)
	adminToken := login(t, server.URL, "admin", "Admin123!")
	operatorToken := login(t, server.URL, "operator", "Operator123!")
	workerToken := login(t, server.URL, "worker", "Worker123!")
	farmDate := milk.FarmToday().Format("2006-01-02")

	status, body := postJSONBody(t, server.URL+"/api/v1/animals", adminToken, map[string]any{
		"animal_no":        "BUF-301",
		"name":             "Ganga",
		"species":          "BUFFALO",
		"sex":              "FEMALE",
		"breed":            "Murrah",
		"life_stage":       "ADULT",
		"age_years":        4,
		"origin":           "BORN_HERE",
		"arrival_date":     "2026-12-01",
		"shed_id":          "33333333-3333-3333-3333-333333333332",
		"milk_eligibility": "ELIGIBLE",
	})
	if status != http.StatusCreated {
		t.Fatalf("register status = %d body = %s", status, body)
	}
	var animal struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &animal); err != nil {
		t.Fatal(err)
	}

	start := map[string]any{
		"animal_id": animal.Data.ID,
		"session":   "MORNING",
	}
	entry := map[string]any{
		"animal_id":       animal.Data.ID,
		"session":         "MORNING",
		"quantity_litres": "6.500",
		"fat_percent":     "6.80",
		"temperature_c":   "38.5",
	}

	adminStartStatus, adminStartBody := postJSONBody(t, server.URL+"/api/v1/milk-entries/starts", adminToken, start)
	if adminStartStatus != http.StatusForbidden {
		t.Fatalf("admin start status = %d body = %s", adminStartStatus, adminStartBody)
	}

	startStatus, startBody := postJSONBody(t, server.URL+"/api/v1/milk-entries/starts", workerToken, start)
	if startStatus != http.StatusCreated {
		t.Fatalf("worker start status = %d body = %s", startStatus, startBody)
	}
	var started struct {
		Data struct {
			Status           string `json:"status"`
			FarmDate         string `json:"farm_date"`
			MilkingStartedAt string `json:"milking_started_at"`
			StartedBy        struct {
				Username string `json:"username"`
			} `json:"started_by"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(startBody), &started); err != nil {
		t.Fatal(err)
	}
	if started.Data.Status != "STARTED" || started.Data.FarmDate != farmDate || started.Data.MilkingStartedAt == "" {
		t.Fatalf("unexpected start: %s", startBody)
	}
	if started.Data.StartedBy.Username != "worker" {
		t.Fatalf("expected milk starter metadata: %s", startBody)
	}
	if _, err := time.Parse(time.RFC3339Nano, started.Data.MilkingStartedAt); err != nil {
		t.Fatalf("milking_started_at = %s", started.Data.MilkingStartedAt)
	}

	adminStatus, adminBody := postJSONBody(t, server.URL+"/api/v1/milk-entries", adminToken, entry)
	if adminStatus != http.StatusForbidden {
		t.Fatalf("admin milk status = %d body = %s", adminStatus, adminBody)
	}

	workerStatus, workerBody := postJSONBody(t, server.URL+"/api/v1/milk-entries", workerToken, entry)
	if workerStatus != http.StatusCreated {
		t.Fatalf("worker milk status = %d body = %s", workerStatus, workerBody)
	}
	var created struct {
		Data struct {
			Status           string `json:"status"`
			FarmDate         string `json:"farm_date"`
			QuantityLitres   string `json:"quantity_litres"`
			FatPercent       string `json:"fat_percent"`
			MilkingStartedAt string `json:"milking_started_at"`
			CollectedAt      string `json:"collected_at"`
			StartedBy        struct {
				Username    string `json:"username"`
				DisplayName string `json:"display_name"`
			} `json:"started_by"`
			SubmittedBy struct {
				Username    string `json:"username"`
				DisplayName string `json:"display_name"`
			} `json:"submitted_by"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(workerBody), &created); err != nil {
		t.Fatal(err)
	}
	if created.Data.Status != "SUBMITTED" || created.Data.FarmDate != farmDate || created.Data.QuantityLitres != "6.500" || created.Data.FatPercent != "6.80" {
		t.Fatalf("unexpected milk entry: %s", workerBody)
	}
	if created.Data.MilkingStartedAt != started.Data.MilkingStartedAt || created.Data.CollectedAt == "" {
		t.Fatalf("expected start and collect times: %s", workerBody)
	}
	if created.Data.StartedBy.Username != "worker" || created.Data.SubmittedBy.Username != "worker" || created.Data.SubmittedBy.DisplayName == "" {
		t.Fatalf("expected milk submitter metadata: %s", workerBody)
	}

	resubmitStatus, resubmitBody := postJSONBody(t, server.URL+"/api/v1/milk-entries", operatorToken, map[string]any{
		"animal_id":       animal.Data.ID,
		"session":         "MORNING",
		"quantity_litres": "7.000",
		"fat_percent":     "7.00",
		"temperature_c":   "39.0",
	})
	if resubmitStatus != http.StatusCreated {
		t.Fatalf("same-day milk resubmit status = %d body = %s", resubmitStatus, resubmitBody)
	}
	var resubmitted struct {
		Data struct {
			QuantityLitres string `json:"quantity_litres"`
			Version        int    `json:"version"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(resubmitBody), &resubmitted); err != nil {
		t.Fatal(err)
	}
	if resubmitted.Data.QuantityLitres != "7.000" || resubmitted.Data.Version < 2 {
		t.Fatalf("expected same-day milk update: %s", resubmitBody)
	}

	eveningStartStatus, eveningStartBody := postJSONBody(t, server.URL+"/api/v1/milk-entries/starts", operatorToken, map[string]any{
		"animal_id": animal.Data.ID,
		"session":   "EVENING",
	})
	if eveningStartStatus != http.StatusCreated {
		t.Fatalf("evening start status = %d body = %s", eveningStartStatus, eveningStartBody)
	}

	eveningStatus, eveningBody := postJSONBody(t, server.URL+"/api/v1/milk-entries", operatorToken, map[string]any{
		"animal_id":       animal.Data.ID,
		"session":         "EVENING",
		"quantity_litres": "5.250",
		"fat_percent":     "6.40",
		"temperature_c":   "38.8",
	})
	if eveningStatus != http.StatusCreated {
		t.Fatalf("evening milk status = %d body = %s", eveningStatus, eveningBody)
	}

	assertStatus(t, server.URL+"/api/v1/milk-entries?farm_date="+farmDate, adminToken, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/milk-entries?animal_id="+animal.Data.ID, workerToken, http.StatusOK)
}
