package integration

import (
	"net/http"
	"testing"

	"sri-renuka-dairy-api/tests/harness"
)

// Cross-checks PDF §4.2 permission matrix (Admin vs Supervisor/Operator) at API layer.
func TestSpecRBAC_OperatorOperationalNotFinancialAdmin(t *testing.T) {
	server := harness.StartAPI(t)
	adminToken := login(t, server.URL, "admin", "Admin123!")
	operatorToken := login(t, server.URL, "operator", "Operator123!")

	assertStatus(t, server.URL+"/api/v1/animals?page=1&page_size=5", operatorToken, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/animals/44444444-4444-4444-4444-444444444401/history", operatorToken, http.StatusForbidden)
	assertStatus(t, server.URL+"/api/v1/reports/overview", operatorToken, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/daily-activities?page=1&page_size=5", operatorToken, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/milk-sales?page=1&page_size=5", operatorToken, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/milk-customers?page=1&page_size=5", operatorToken, http.StatusOK)

	assertStatus(t, server.URL+"/api/v1/users", operatorToken, http.StatusForbidden)
	assertStatus(t, server.URL+"/api/v1/roles", operatorToken, http.StatusForbidden)
	assertStatus(t, server.URL+"/api/v1/audit-logs", operatorToken, http.StatusForbidden)

	registerStatus, _ := postJSONBody(t, server.URL+"/api/v1/animals", operatorToken, map[string]any{
		"name":             "OperatorCannotRegister",
		"species":          "BUFFALO",
		"sex":              "FEMALE",
		"life_stage":       "ADULT",
		"origin":           "BORN_HERE",
		"arrival_date":     "2026-12-01",
		"shed_id":          "33333333-3333-3333-3333-333333333332",
		"milk_eligibility": "ELIGIBLE",
	})
	if registerStatus != http.StatusForbidden {
		t.Fatalf("operator register status = %d, want 403 (PDF §4.2 animal master)", registerStatus)
	}

	assertStatus(t, server.URL+"/api/v1/users", adminToken, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/audit-logs", adminToken, http.StatusOK)
}

func TestSpecRBAC_WorkerDailyActivityOnlyScope(t *testing.T) {
	server := harness.StartAPI(t)
	workerToken := login(t, server.URL, "worker", "Worker123!")

	assertStatus(t, server.URL+"/api/v1/daily-activities?page=1&page_size=5", workerToken, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/milk-entries?page=1&page_size=5", workerToken, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/reports/overview", workerToken, http.StatusForbidden)
	assertStatus(t, server.URL+"/api/v1/bills?status=SUBMITTED", workerToken, http.StatusForbidden)
}
