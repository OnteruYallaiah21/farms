package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/tests/harness"
)

func TestAPI_HerdReportsDeactivateAnimalsForMilkAndFeed(t *testing.T) {
	server := harness.StartAPI(t)
	adminToken := login(t, server.URL, "admin", "Admin123!")
	operatorToken := login(t, server.URL, "operator", "Operator123!")
	workerToken := login(t, server.URL, "worker", "Worker123!")

	status, body := postJSONBody(t, server.URL+"/api/v1/animals", adminToken, map[string]any{
		"animal_no":        "BUF-501",
		"name":             "Ganga",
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
			ID      string `json:"id"`
			Version int    `json:"version"`
			Status  string `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &animal); err != nil {
		t.Fatal(err)
	}

	adminReportStatus, adminReportBody := postHerdReport(t, server.URL, adminToken, "INCIDENT", animal.Data.ID, "Admin should not submit")
	if adminReportStatus != http.StatusForbidden {
		t.Fatalf("admin report status = %d body = %s", adminReportStatus, adminReportBody)
	}

	incidentStatus, incidentBody := postHerdReport(t, server.URL, workerToken, "INCIDENT", animal.Data.ID, "Limping on the left side")
	if incidentStatus != http.StatusCreated {
		t.Fatalf("incident status = %d body = %s", incidentStatus, incidentBody)
	}
	var incident struct {
		Data struct {
			ID         string `json:"id"`
			Kind       string `json:"kind"`
			ReportedBy struct {
				Username string `json:"username"`
			} `json:"reported_by"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(incidentBody), &incident); err != nil {
		t.Fatal(err)
	}
	if incident.Data.Kind != "INCIDENT" || incident.Data.ReportedBy.Username != "worker" {
		t.Fatalf("unexpected incident: %s", incidentBody)
	}

	reported := getAnimal(t, server.URL, adminToken, animal.Data.ID)
	if reported.Status != "REPORTED" {
		t.Fatalf("status after incident = %s", reported.Status)
	}

	milkStatus, milkBody := postJSONBody(t, server.URL+"/api/v1/milk-entries/starts", workerToken, map[string]any{
		"animal_id": animal.Data.ID,
		"session":   "MORNING",
	})
	if milkStatus != http.StatusUnprocessableEntity {
		t.Fatalf("milk after incident status = %d body = %s", milkStatus, milkBody)
	}
	feedStatus, feedBody := postJSONBody(t, server.URL+"/api/v1/feed-entries", operatorToken, map[string]any{
		"animal_id":   animal.Data.ID,
		"session":     "MORNING",
		"feed_type":   "DRY_FODDER",
		"quantity_kg": "3.000",
	})
	if feedStatus != http.StatusUnprocessableEntity {
		t.Fatalf("feed after incident status = %d body = %s", feedStatus, feedBody)
	}

	imageStatus, imageType := getHerdReportImage(t, server.URL, adminToken, incident.Data.ID)
	if imageStatus != http.StatusOK || imageType != "image/png" {
		t.Fatalf("image status = %d type = %s", imageStatus, imageType)
	}

	deathStatus, deathBody := postHerdReport(t, server.URL, operatorToken, "DEATH", animal.Data.ID, "Found dead in the shed")
	if deathStatus != http.StatusCreated {
		t.Fatalf("death status = %d body = %s", deathStatus, deathBody)
	}
	dead := getAnimal(t, server.URL, adminToken, animal.Data.ID)
	if dead.Status != "DEAD" {
		t.Fatalf("status after death = %s", dead.Status)
	}

	restoreStatus, restoreBody := postJSONBody(t, server.URL+"/api/v1/animals/"+animal.Data.ID+"/status", adminToken, map[string]any{
		"status":           "ACTIVE",
		"reason":           "Death report was a mistake",
		"expected_version": dead.Version,
	})
	if restoreStatus != http.StatusOK {
		t.Fatalf("restore status = %d body = %s", restoreStatus, restoreBody)
	}

	birthAnimalStatus, birthAnimalBody := postJSONBody(t, server.URL+"/api/v1/animals", adminToken, map[string]any{
		"animal_no":        "BUF-502",
		"name":             "Kaveri",
		"species":          "BUFFALO",
		"sex":              "FEMALE",
		"life_stage":       "ADULT",
		"age_years":        4,
		"origin":           "BORN_HERE",
		"arrival_date":     "2026-12-01",
		"shed_id":          "33333333-3333-3333-3333-333333333332",
		"milk_eligibility": "ELIGIBLE",
	})
	if birthAnimalStatus != http.StatusCreated {
		t.Fatalf("birth mother register status = %d body = %s", birthAnimalStatus, birthAnimalBody)
	}
	var mother struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(birthAnimalBody), &mother); err != nil {
		t.Fatal(err)
	}
	birthStatus, birthBody := postHerdReport(t, server.URL, workerToken, "BIRTH", mother.Data.ID, "Calf born this morning")
	if birthStatus != http.StatusCreated {
		t.Fatalf("birth status = %d body = %s", birthStatus, birthBody)
	}
	afterBirth := getAnimal(t, server.URL, adminToken, mother.Data.ID)
	if afterBirth.Status != "ACTIVE" {
		t.Fatalf("mother status after birth = %s", afterBirth.Status)
	}
}

type animalStatus struct {
	Status  string `json:"status"`
	Version int    `json:"version"`
}

func getAnimal(t *testing.T, base, token, id string) animalStatus {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, base+"/api/v1/animals/"+id, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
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
		t.Fatalf("get animal status = %d body = %s", resp.StatusCode, payload)
	}
	var body struct {
		Data animalStatus `json:"data"`
	}
	if err := json.Unmarshal(payload, &body); err != nil {
		t.Fatal(err)
	}
	return body.Data
}

func postHerdReport(t *testing.T, base, token, kind, animalID, notes string) (int, string) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	_ = writer.WriteField("kind", kind)
	_ = writer.WriteField("animal_id", animalID)
	_ = writer.WriteField("notes", notes)
	if kind == "INCIDENT" {
		_ = writer.WriteField("temperature_c", "39.5")
	}
	part, err := writer.CreateFormFile("image", "report.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(tinyPNG()); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, base+"/api/v1/herd-reports", &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Idempotency-Key", "report-"+uuid.NewString())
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

func getHerdReportImage(t *testing.T, base, token, id string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, base+"/api/v1/herd-reports/"+id+"/image", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, resp.Header.Get("Content-Type")
}

func tinyPNG() []byte {
	return []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D,
		0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4, 0x89, 0x00, 0x00, 0x00,
		0x0A, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9C, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0D, 0x0A, 0x2D, 0xB4, 0x00, 0x00, 0x00, 0x00, 0x49,
		0x45, 0x4E, 0x44, 0xAE, 0x42, 0x60, 0x82,
	}
}
