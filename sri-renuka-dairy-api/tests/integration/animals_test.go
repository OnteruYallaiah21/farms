package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/tests/harness"
)

func TestAPI_RegisterAnimalAndProtectPurchase(t *testing.T) {
	server := harness.StartAPI(t)
	adminToken := login(t, server.URL, "admin", "Admin123!")
	operatorToken := login(t, server.URL, "operator", "Operator123!")

	status, body := postJSONBody(t, server.URL+"/api/v1/animals", adminToken, map[string]any{
		"animal_no":        "BUF-101",
		"name":             "Lakshmi",
		"species":          "BUFFALO",
		"sex":              "FEMALE",
		"breed":            "Murrah",
		"life_stage":       "ADULT",
		"age_years":        4,
		"origin":           "PURCHASED",
		"arrival_date":     "2026-12-01",
		"shed_id":          "33333333-3333-3333-3333-333333333332",
		"milk_eligibility": "PENDING",
		"purchase": map[string]any{
			"purchase_date":  "2026-12-01",
			"seller_name":    "Ramesh",
			"seller_phone":   "9123456780",
			"seller_village": "Guntur",
			"price_inr":      "85000.00",
			"invoice_no":     "INV-101",
			"extra_costs": []map[string]string{
				{"type": "TRANSPORT", "amount_inr": "1200.00"},
			},
			"payment": map[string]string{
				"amount_inr": "40000.00",
				"method":     "CASH",
				"paid_at":    "2026-12-01",
			},
		},
	})
	if status != http.StatusCreated {
		t.Fatalf("register status = %d body = %s", status, body)
	}
	if strings.Contains(body, "85000") || strings.Contains(body, "Ramesh") {
		t.Fatalf("register response leaked purchase details: %s", body)
	}

	var created struct {
		Data struct {
			ID       string `json:"id"`
			AnimalNo string `json:"animal_no"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &created); err != nil {
		t.Fatal(err)
	}
	if created.Data.AnimalNo != "BF-001" {
		t.Fatalf("animal_no = %s", created.Data.AnimalNo)
	}

	status, second := postJSONBody(t, server.URL+"/api/v1/animals", adminToken, map[string]any{
		"name":             "Narmada",
		"species":          "BUFFALO",
		"sex":              "FEMALE",
		"breed":            "Murrah",
		"life_stage":       "ADULT",
		"age_years":        5,
		"origin":           "BORN_HERE",
		"arrival_date":     "2026-12-02",
		"shed_id":          "33333333-3333-3333-3333-333333333332",
		"milk_eligibility": "ELIGIBLE",
	})
	if status != http.StatusCreated {
		t.Fatalf("second register status = %d body = %s", status, second)
	}
	var createdSecond struct {
		Data struct {
			AnimalNo string `json:"animal_no"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(second), &createdSecond); err != nil {
		t.Fatal(err)
	}
	if createdSecond.Data.AnimalNo != "BF-002" {
		t.Fatalf("second animal_no = %s", createdSecond.Data.AnimalNo)
	}

	assertStatus(t, server.URL+"/api/v1/animals", operatorToken, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/animals/"+created.Data.ID+"/purchase", operatorToken, http.StatusForbidden)
	assertStatus(t, server.URL+"/api/v1/animals/"+created.Data.ID+"/purchase", adminToken, http.StatusOK)
	purchaseStatus, purchaseBody := getJSONBody(t, server.URL+"/api/v1/animals/"+created.Data.ID+"/purchase", adminToken)
	if purchaseStatus != http.StatusOK {
		t.Fatalf("purchase status = %d body = %s", purchaseStatus, purchaseBody)
	}
	var purchase struct {
		Data struct {
			SellerPhone *string `json:"seller_phone"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(purchaseBody), &purchase); err != nil {
		t.Fatal(err)
	}
	if purchase.Data.SellerPhone == nil || *purchase.Data.SellerPhone != "9123456780" {
		t.Fatalf("seller_phone = %v body = %s", purchase.Data.SellerPhone, purchaseBody)
	}
	assertStatus(t, server.URL+"/api/v1/reports/overview", adminToken, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/reports/overview", operatorToken, http.StatusOK)
	overviewStatus, overviewBody := getJSONBody(t, server.URL+"/api/v1/reports/overview", adminToken)
	if overviewStatus != http.StatusOK {
		t.Fatalf("overview status = %d body = %s", overviewStatus, overviewBody)
	}
	var overview struct {
		Data struct {
			AnimalsTotal   int `json:"animals_total"`
			BuffaloAnimals int `json:"buffalo_animals"`
			FemaleAnimals  int `json:"female_animals"`
			MaleAnimals    int `json:"male_animals"`
			CalfAnimals    int `json:"calf_animals"`
			AdultAnimals   int `json:"adult_animals"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(overviewBody), &overview); err != nil {
		t.Fatal(err)
	}
	if overview.Data.AnimalsTotal != 2 || overview.Data.BuffaloAnimals != 2 || overview.Data.FemaleAnimals != 2 || overview.Data.MaleAnimals != 0 {
		t.Fatalf("overview herd totals = %+v", overview.Data)
	}
	if overview.Data.CalfAnimals != 0 || overview.Data.AdultAnimals != 2 {
		t.Fatalf("overview life stage totals = %+v", overview.Data)
	}
	calfListStatus, calfListBody := getJSONBody(t, server.URL+"/api/v1/animals?life_stage=CALF", adminToken)
	if calfListStatus != http.StatusOK {
		t.Fatalf("calf list status = %d body = %s", calfListStatus, calfListBody)
	}
	var calfList struct {
		Data []struct {
			LifeStage string `json:"life_stage"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(calfListBody), &calfList); err != nil {
		t.Fatal(err)
	}
	if len(calfList.Data) != 0 {
		t.Fatalf("calf list length = %d", len(calfList.Data))
	}
	assertStatus(t, server.URL+"/api/v1/animals/"+created.Data.ID+"/history", operatorToken, http.StatusForbidden)
	assertStatus(t, server.URL+"/api/v1/animals/"+created.Data.ID+"/history", adminToken, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/sheds", adminToken, http.StatusOK)

	status, updated := patchAnimalJSONBody(t, server.URL+"/api/v1/animals/"+created.Data.ID, adminToken, map[string]any{
		"name":              "Lakshmi Devi",
		"species":           "BUFFALO",
		"sex":               "FEMALE",
		"breed":             "Murrah",
		"life_stage":        "ADULT",
		"arrival_date":      "2026-12-01",
		"shed_id":           "33333333-3333-3333-3333-333333333332",
		"colour":            "Black",
		"marks":             "None",
		"initial_weight_kg": "462",
		"milk_eligibility":  "ELIGIBLE",
		"reason":            "Corrected name and weight",
		"expected_version":  1,
	})
	if status != http.StatusOK {
		t.Fatalf("admin update status = %d body = %s", status, updated)
	}
	if !strings.Contains(updated, "Lakshmi Devi") || !strings.Contains(updated, "462") {
		t.Fatalf("update response missing edited fields: %s", updated)
	}

	status, forbidden := patchAnimalJSONBody(t, server.URL+"/api/v1/animals/"+created.Data.ID, operatorToken, map[string]any{
		"name":             "Should fail",
		"species":          "BUFFALO",
		"sex":              "FEMALE",
		"life_stage":       "ADULT",
		"arrival_date":     "2026-12-01",
		"shed_id":          "33333333-3333-3333-3333-333333333332",
		"reason":           "Operator cannot edit",
		"expected_version": 2,
	})
	if status != http.StatusForbidden {
		t.Fatalf("operator update status = %d body = %s", status, forbidden)
	}
}

func patchAnimalJSONBody(t *testing.T, url, token string, body any) (int, string) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPatch, url, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "test-"+uuid.NewString())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(payload)
}

func postJSONBody(t *testing.T, url, token string, body any) (int, string) {
	t.Helper()
	return postJSONBodyWithKey(t, url, token, "test-"+uuid.NewString(), body)
}

func postJSONBodyWithKey(t *testing.T, url, token, key string, body any) (int, string) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(payload)
}
