package integration

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"sri-renuka-dairy-api/tests/harness"
)

func TestAPI_HealthHoldsAndTreatments(t *testing.T) {
	server := harness.StartAPI(t)
	adminToken := login(t, server.URL, "admin", "Admin123!")
	operatorToken := login(t, server.URL, "operator", "Operator123!")
	animalID := registerActiveAnimal(t, server.URL, adminToken)

	assertStatus(t, server.URL+"/api/v1/health-holds?page=1&page_size=20", adminToken, http.StatusOK)

	holdPayload := map[string]any{
		"animal_id":         animalID,
		"restriction_kind":  "MILK",
		"reason":            "Fever observed during evening check",
	}
	status, body := postJSONBody(t, server.URL+"/api/v1/health-holds", operatorToken, holdPayload)
	if status != http.StatusCreated {
		t.Fatalf("create hold status = %d body = %s", status, body)
	}
	if !strings.Contains(body, "ACTIVE") {
		t.Fatalf("expected ACTIVE hold: %s", body)
	}

	var holdEnvelope struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &holdEnvelope); err != nil {
		t.Fatal(err)
	}
	holdID := holdEnvelope.Data.ID
	if holdID == "" {
		t.Fatal("expected hold id")
	}

	dupStatus, dupBody := postJSONBody(t, server.URL+"/api/v1/health-holds", operatorToken, holdPayload)
	if dupStatus != http.StatusConflict {
		t.Fatalf("duplicate milk hold status = %d body = %s", dupStatus, dupBody)
	}

	releaseStatus, releaseBody := postJSONBody(t, server.URL+"/api/v1/health-holds/"+holdID+"/release", operatorToken, map[string]any{
		"evidence": "Temperature normal for 48 hours; vet clearance noted",
	})
	if releaseStatus != http.StatusOK {
		t.Fatalf("release hold status = %d body = %s", releaseStatus, releaseBody)
	}

	treatmentPayload := map[string]any{
		"animal_id": animalID,
		"medicine":  "Oxytetracycline",
		"dose":      "15.000",
		"unit":      "ml",
		"notes":     "IM dose after vet visit",
	}
	treatStatus, treatBody := postJSONBody(t, server.URL+"/api/v1/treatments", operatorToken, treatmentPayload)
	if treatStatus != http.StatusCreated {
		t.Fatalf("create treatment status = %d body = %s", treatStatus, treatBody)
	}

	assertStatus(t, server.URL+"/api/v1/treatments?page=1&page_size=20", adminToken, http.StatusOK)
}