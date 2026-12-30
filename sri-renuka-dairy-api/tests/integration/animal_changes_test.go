package integration

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"sri-renuka-dairy-api/tests/harness"
)

func TestAPI_OperatorAnimalCorrectionGoesToAdmin(t *testing.T) {
	server := harness.StartAPI(t)
	adminToken := login(t, server.URL, "admin", "Admin123!")
	operatorToken := login(t, server.URL, "operator", "Operator123!")
	workerToken := login(t, server.URL, "worker", "Worker123!")

	status, body := postJSONBody(t, server.URL+"/api/v1/animals", adminToken, map[string]any{
		"animal_no":        "BUF-303",
		"name":             "Wrong Name",
		"species":          "BUFFALO",
		"sex":              "FEMALE",
		"breed":            "Murrah",
		"life_stage":       "ADULT",
		"age_years":        4,
		"origin":           "BORN_HERE",
		"arrival_date":     "2026-12-01",
		"shed_id":          "33333333-3333-3333-3333-333333333332",
		"milk_eligibility": "PENDING",
	})
	if status != http.StatusCreated {
		t.Fatalf("register status = %d body = %s", status, body)
	}
	var created struct {
		Data struct {
			ID       string `json:"id"`
			AnimalNo string `json:"animal_no"`
			Version  int    `json:"version"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &created); err != nil {
		t.Fatal(err)
	}

	change := map[string]any{
		"kind":      "CORRECTION",
		"animal_id": created.Data.ID,
		"reason":    "Name on the tag does not match the register",
		"proposed_value": map[string]any{
			"animal_no":        created.Data.AnimalNo,
			"name":             "Ganga",
			"species":          "BUFFALO",
			"sex":              "FEMALE",
			"breed":            "Murrah",
			"life_stage":       "ADULT",
			"arrival_date":     "2026-12-01",
			"shed_id":          "33333333-3333-3333-3333-333333333332",
			"milk_eligibility": "PENDING",
		},
	}
	locked := map[string]any{
		"kind":      "CORRECTION",
		"animal_id": created.Data.ID,
		"reason":    "Trying to rewrite the permanent number",
		"proposed_value": map[string]any{
			"animal_no":        "BF-999",
			"name":             "Ganga",
			"species":          "BUFFALO",
			"sex":              "FEMALE",
			"breed":            "Murrah",
			"life_stage":       "ADULT",
			"arrival_date":     "2026-12-01",
			"shed_id":          "33333333-3333-3333-3333-333333333332",
			"milk_eligibility": "PENDING",
		},
	}
	status, body = postJSONBody(t, server.URL+"/api/v1/animal-change-requests", operatorToken, locked)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("locked animal number status = %d body = %s", status, body)
	}

	status, body = postJSONBody(t, server.URL+"/api/v1/animal-change-requests", workerToken, change)
	if status != http.StatusForbidden {
		t.Fatalf("worker correction status = %d body = %s", status, body)
	}
	status, body = postJSONBody(t, server.URL+"/api/v1/animal-change-requests", operatorToken, change)
	if status != http.StatusCreated {
		t.Fatalf("operator correction status = %d body = %s", status, body)
	}
	if strings.Contains(body, "price_inr") || strings.Contains(body, "seller_name") {
		t.Fatalf("operator correction leaked purchase details: %s", body)
	}
	var requested struct {
		Data struct {
			ID      string `json:"id"`
			Status  string `json:"status"`
			Version int    `json:"version"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &requested); err != nil {
		t.Fatal(err)
	}
	if requested.Data.Status != "PENDING" {
		t.Fatalf("status = %s", requested.Data.Status)
	}

	assertStatus(t, server.URL+"/api/v1/animal-change-requests?status=PENDING", adminToken, http.StatusOK)
	status, body = postJSONBody(t, server.URL+"/api/v1/animal-change-requests/"+requested.Data.ID+"/decisions", operatorToken, map[string]any{
		"decision":         "approve",
		"comment":          "Operator cannot decide",
		"expected_version": requested.Data.Version,
	})
	if status != http.StatusForbidden {
		t.Fatalf("operator decision status = %d body = %s", status, body)
	}
	status, body = postJSONBody(t, server.URL+"/api/v1/animal-change-requests/"+requested.Data.ID+"/decisions", adminToken, map[string]any{
		"decision":         "approve",
		"comment":          "Tag and register now match.",
		"expected_version": requested.Data.Version,
	})
	if status != http.StatusOK {
		t.Fatalf("admin decision status = %d body = %s", status, body)
	}

	req, err := http.NewRequest(http.MethodGet, server.URL+"/api/v1/animals/"+created.Data.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("animal get status = %d body = %s", resp.StatusCode, payload)
	}
	if !strings.Contains(string(payload), `"name":"Ganga"`) {
		t.Fatalf("approved correction did not update animal name: %s", payload)
	}
}
