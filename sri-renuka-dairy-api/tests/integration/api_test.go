package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"sri-renuka-dairy-api/tests/harness"
)

func TestAPI_UnauthenticatedFarms(t *testing.T) {
	server := harness.StartAPI(t)
	resp, err := http.Get(server.URL + "/api/v1/farms")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestAPI_LoginAndProtectedReads(t *testing.T) {
	server := harness.StartAPI(t)
	token := login(t, server.URL, "admin", "Admin123!")

	assertStatus(t, server.URL+"/api/v1/auth/me", token, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/farms", token, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/farms/11111111-1111-1111-1111-111111111111", token, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/users", token, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/users/22222222-2222-2222-2222-222222222221", token, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/roles", token, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/permissions", token, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/audit-logs", token, http.StatusOK)
}

func TestAPI_WorkerAuthorization(t *testing.T) {
	server := harness.StartAPI(t)
	token := login(t, server.URL, "worker", "Worker123!")
	assertStatus(t, server.URL+"/api/v1/farms", token, http.StatusOK)
	assertStatus(t, server.URL+"/api/v1/users", token, http.StatusForbidden)
	assertStatus(t, server.URL+"/api/v1/roles", token, http.StatusForbidden)
	assertStatus(t, server.URL+"/api/v1/audit-logs", token, http.StatusForbidden)
}

func TestAPI_OperatorCannotReadAudit(t *testing.T) {
	server := harness.StartAPI(t)
	token := login(t, server.URL, "operator", "Operator123!")
	assertStatus(t, server.URL+"/api/v1/audit-logs", token, http.StatusForbidden)
}

func TestAPI_CreateUserAndFarm(t *testing.T) {
	server := harness.StartAPI(t)
	token := login(t, server.URL, "admin", "Admin123!")

	createUser, createUserBody := postJSONBody(t, server.URL+"/api/v1/users", token, map[string]string{
		"username": "nightshift", "password": "Worker123!", "display_name": "Night Shift", "role": "WORKER",
		"email": "nightshift@sri-renuka.local", "phone": "9000000001",
	})
	if createUser != http.StatusCreated {
		t.Fatalf("create user status = %d body = %s", createUser, createUserBody)
	}

	createFarm, createFarmBody := postJSONBody(t, server.URL+"/api/v1/farms", token, map[string]string{
		"name": "North Farm", "code": "NORTH",
	})
	if createFarm != http.StatusCreated {
		t.Fatalf("create farm status = %d body = %s", createFarm, createFarmBody)
	}
}

func TestAPI_InvalidLogin(t *testing.T) {
	server := harness.StartAPI(t)
	status := postJSON(t, server.URL+"/api/v1/auth/login", "", map[string]string{
		"username": "admin", "password": "Wrong123!",
	})
	if status != http.StatusUnauthorized {
		t.Fatalf("status = %d", status)
	}
}

func login(t *testing.T, base, username, password string) string {
	t.Helper()
	raw, _ := json.Marshal(map[string]string{"username": username, "password": password})
	resp, err := http.Post(base+"/api/v1/auth/login", "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login status = %d", resp.StatusCode)
	}
	var payload struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.Data.AccessToken == "" {
		t.Fatal("missing access token")
	}
	return payload.Data.AccessToken
}

func assertStatus(t *testing.T, url, token string, want int) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != want {
		t.Fatalf("%s status = %d, want %d", url, resp.StatusCode, want)
	}
}

func postJSON(t *testing.T, url, token string, body any) int {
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
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}
