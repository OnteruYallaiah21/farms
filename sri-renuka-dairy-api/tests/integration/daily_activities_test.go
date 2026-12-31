package integration

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"sri-renuka-dairy-api/tests/harness"
)

// Spec ref: PDF §3.3 Daily Animal Activity — morning/evening milk, fat, temperature, weight, feed, water, behaviour.
func TestAPI_DailyActivities_CreateListAndDuplicateGuard(t *testing.T) {
	server := harness.StartAPI(t)
	adminToken := login(t, server.URL, "admin", "Admin123!")
	operatorToken := login(t, server.URL, "operator", "Operator123!")
	workerToken := login(t, server.URL, "worker", "Worker123!")

	animalID := registerActiveAnimal(t, server.URL, adminToken)

	assertStatus(t, server.URL+"/api/v1/daily-activities?page=1&page_size=20", adminToken, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/daily-activities?page=1&page_size=20", operatorToken, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/daily-activities?page=1&page_size=20", workerToken, http.StatusOK)

	payload := map[string]any{
		"animal_id":            animalID,
		"session":              "MORNING",
		"milk_quantity_litres": "5.250",
		"fat_percent":          "6.50",
		"temperature_c":        "38.5",
		"feed_intake":          "NORMAL",
		"water_intake":         "NORMAL",
		"behaviour":            "NORMAL",
		"abnormal_observed":    false,
		"remarks":              "Spec morning entry",
	}

	status, body := postJSONBody(t, server.URL+"/api/v1/daily-activities", operatorToken, payload)
	if status != http.StatusCreated {
		t.Fatalf("create status = %d body = %s", status, body)
	}
	if !strings.Contains(body, "5.250") && !strings.Contains(body, "5.25") {
		t.Fatalf("expected milk quantity in response: %s", body)
	}

	dupStatus, dupBody := postJSONBody(t, server.URL+"/api/v1/daily-activities", workerToken, payload)
	if dupStatus != http.StatusConflict {
		t.Fatalf("duplicate status = %d body = %s", dupStatus, dupBody)
	}

	invalidStatus, invalidBody := postJSONBody(t, server.URL+"/api/v1/daily-activities", operatorToken, map[string]any{
		"animal_id":         animalID,
		"session":           "EVENING",
		"feed_intake":       "NORMAL",
		"water_intake":      "NORMAL",
		"behaviour":         "UNUSUAL",
		"abnormal_observed": true,
	})
	if invalidStatus != http.StatusUnprocessableEntity {
		t.Fatalf("abnormal without notes status = %d body = %s", invalidStatus, invalidBody)
	}
}

func registerActiveAnimal(t *testing.T, base, adminToken string) string {
	t.Helper()
	status, body := postJSONBody(t, base+"/api/v1/animals", adminToken, map[string]any{
		"name":             "DailyActivitySpec",
		"species":          "BUFFALO",
		"sex":              "FEMALE",
		"breed":            "Murrah",
		"life_stage":       "ADULT",
		"age_years":        3,
		"origin":           "BORN_HERE",
		"arrival_date":     "2026-12-01",
		"shed_id":          "33333333-3333-3333-3333-333333333332",
		"milk_eligibility": "ELIGIBLE",
	})
	if status != http.StatusCreated {
		t.Fatalf("register status = %d body = %s", status, body)
	}
	var created struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &created); err != nil {
		t.Fatal(err)
	}
	return created.Data.ID
}
