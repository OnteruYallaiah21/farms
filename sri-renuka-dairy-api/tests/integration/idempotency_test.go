package integration

import (
	"encoding/json"
	"net/http"
	"testing"

	"sri-renuka-dairy-api/tests/harness"
)

func TestAPI_IdempotentFinancialAndAnimalPosts(t *testing.T) {
	server := harness.StartAPI(t)
	adminToken := login(t, server.URL, "admin", "Admin123!")

	entry := map[string]any{
		"entry_date":  "2026-12-24",
		"category":    "FEED",
		"description": "Idempotent concentrate",
		"amount_inr":  "1800.00",
		"method":      "CASH",
		"payee":       "Local mill",
	}
	key := "finance-retry-01"
	status, first := postJSONBodyWithKey(t, server.URL+"/api/v1/financial-entries", adminToken, key, entry)
	if status != http.StatusCreated {
		t.Fatalf("first financial status = %d body = %s", status, first)
	}
	status, replay := postJSONBodyWithKey(t, server.URL+"/api/v1/financial-entries", adminToken, key, entry)
	if status != http.StatusCreated {
		t.Fatalf("replay financial status = %d body = %s", status, replay)
	}
	if dataID(t, first) != dataID(t, replay) {
		t.Fatalf("replay created a second financial entry: %s vs %s", first, replay)
	}

	changed := map[string]any{
		"entry_date":  "2026-12-24",
		"category":    "FEED",
		"description": "Changed concentrate",
		"amount_inr":  "1900.00",
		"method":      "CASH",
		"payee":       "Local mill",
	}
	status, conflict := postJSONBodyWithKey(t, server.URL+"/api/v1/financial-entries", adminToken, key, changed)
	if status != http.StatusConflict {
		t.Fatalf("changed payload status = %d body = %s", status, conflict)
	}

	status, missing := postJSONBodyWithKey(t, server.URL+"/api/v1/financial-entries", adminToken, "", entry)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("missing key status = %d body = %s", status, missing)
	}

	animal := map[string]any{
		"animal_no":        "BUF-202",
		"name":             "Ganga",
		"species":          "BUFFALO",
		"sex":              "FEMALE",
		"breed":            "Murrah",
		"life_stage":       "ADULT",
		"age_years":        5,
		"origin":           "PURCHASED",
		"arrival_date":     "2026-12-02",
		"shed_id":          "33333333-3333-3333-3333-333333333332",
		"milk_eligibility": "PENDING",
		"purchase": map[string]any{
			"purchase_date": "2026-12-02",
			"seller_name":   "Sita",
			"price_inr":     "72000.00",
		},
	}
	animalKey := "animal-retry-01"
	status, created := postJSONBodyWithKey(t, server.URL+"/api/v1/animals", adminToken, animalKey, animal)
	if status != http.StatusCreated {
		t.Fatalf("first animal status = %d body = %s", status, created)
	}
	status, animalReplay := postJSONBodyWithKey(t, server.URL+"/api/v1/animals", adminToken, animalKey, animal)
	if status != http.StatusCreated {
		t.Fatalf("animal replay status = %d body = %s", status, animalReplay)
	}
	if dataID(t, created) != dataID(t, animalReplay) {
		t.Fatalf("animal replay created a second animal: %s vs %s", created, animalReplay)
	}
}

func dataID(t *testing.T, body string) string {
	t.Helper()
	var payload struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Data.ID == "" {
		t.Fatalf("missing id in %s", body)
	}
	return payload.Data.ID
}
