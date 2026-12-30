package integration

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"sri-renuka-dairy-api/internal/modules/feed"
	"sri-renuka-dairy-api/tests/harness"
)

func TestAPI_DailyFeedSubmitLocksAnimalType(t *testing.T) {
	server := harness.StartAPI(t)
	adminToken := login(t, server.URL, "admin", "Admin123!")
	operatorToken := login(t, server.URL, "operator", "Operator123!")
	workerToken := login(t, server.URL, "worker", "Worker123!")
	farmDate := feed.FarmToday().Format("2006-01-02")

	status, body := postJSONBody(t, server.URL+"/api/v1/animals", adminToken, map[string]any{
		"animal_no":        "BUF-401",
		"name":             "Yamuna",
		"species":          "BUFFALO",
		"sex":              "FEMALE",
		"breed":            "Murrah",
		"life_stage":       "ADULT",
		"age_years":        5,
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

	entry := map[string]any{
		"animal_id":   animal.Data.ID,
		"session":     "MORNING",
		"feed_type":   "DRY_FODDER",
		"quantity_kg": "4.500",
	}

	adminStatus, adminBody := postJSONBody(t, server.URL+"/api/v1/feed-entries", adminToken, entry)
	if adminStatus != http.StatusForbidden {
		t.Fatalf("admin feed status = %d body = %s", adminStatus, adminBody)
	}

	workerStatus, workerBody := postJSONBody(t, server.URL+"/api/v1/feed-entries", workerToken, entry)
	if workerStatus != http.StatusCreated {
		t.Fatalf("worker feed status = %d body = %s", workerStatus, workerBody)
	}
	var created struct {
		Data struct {
			Status      string `json:"status"`
			FarmDate    string `json:"farm_date"`
			FeedType    string `json:"feed_type"`
			FeedName    string `json:"feed_name"`
			QuantityKg  string `json:"quantity_kg"`
			FedAt       string `json:"fed_at"`
			SubmittedBy struct {
				Username    string `json:"username"`
				DisplayName string `json:"display_name"`
			} `json:"submitted_by"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(workerBody), &created); err != nil {
		t.Fatal(err)
	}
	if created.Data.Status != "SUBMITTED" || created.Data.FarmDate != farmDate || created.Data.FeedType != "DRY_FODDER" || created.Data.FeedName != "Dry fodder" || created.Data.QuantityKg != "4.500" {
		t.Fatalf("unexpected feed entry: %s", workerBody)
	}
	if _, err := time.Parse(time.RFC3339Nano, created.Data.FedAt); err != nil {
		t.Fatalf("fed_at = %s", created.Data.FedAt)
	}
	if created.Data.SubmittedBy.Username != "worker" || created.Data.SubmittedBy.DisplayName == "" {
		t.Fatalf("expected feed submitter metadata: %s", workerBody)
	}

	resubmitStatus, resubmitBody := postJSONBody(t, server.URL+"/api/v1/feed-entries", operatorToken, map[string]any{
		"animal_id":   animal.Data.ID,
		"session":     "MORNING",
		"feed_type":   "DRY_FODDER",
		"quantity_kg": "5.000",
	})
	if resubmitStatus != http.StatusCreated {
		t.Fatalf("same-day feed resubmit status = %d body = %s", resubmitStatus, resubmitBody)
	}
	var resubmitted struct {
		Data struct {
			QuantityKg string `json:"quantity_kg"`
			Version    int    `json:"version"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(resubmitBody), &resubmitted); err != nil {
		t.Fatal(err)
	}
	if resubmitted.Data.QuantityKg != "5.000" || resubmitted.Data.Version < 2 {
		t.Fatalf("expected same-day feed update: %s", resubmitBody)
	}

	concentrateStatus, concentrateBody := postJSONBody(t, server.URL+"/api/v1/feed-entries", operatorToken, map[string]any{
		"animal_id":   animal.Data.ID,
		"session":     "MORNING",
		"feed_type":   "CONCENTRATE",
		"quantity_kg": "2.000",
	})
	if concentrateStatus != http.StatusCreated {
		t.Fatalf("concentrate feed status = %d body = %s", concentrateStatus, concentrateBody)
	}

	assertStatus(t, server.URL+"/api/v1/feed-entries?farm_date="+farmDate, adminToken, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/feed-entries?animal_id="+animal.Data.ID, workerToken, http.StatusOK)
}
