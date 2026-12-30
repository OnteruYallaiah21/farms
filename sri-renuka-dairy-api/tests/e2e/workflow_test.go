package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"sri-renuka-dairy-api/tests/harness"
)

func TestAdminWorkflow_LoginRefreshLogout(t *testing.T) {
	server := harness.StartAPI(t)

	loginBody, _ := json.Marshal(map[string]string{"username": "admin", "password": "Admin123!"})
	loginResp, err := http.Post(server.URL+"/api/v1/auth/login", "application/json", bytes.NewReader(loginBody))
	if err != nil {
		t.Fatal(err)
	}
	defer loginResp.Body.Close()
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("login status = %d", loginResp.StatusCode)
	}
	var loginPayload struct {
		Data struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		} `json:"data"`
	}
	if err := json.NewDecoder(loginResp.Body).Decode(&loginPayload); err != nil {
		t.Fatal(err)
	}

	meReq, _ := http.NewRequest(http.MethodGet, server.URL+"/api/v1/auth/me", nil)
	meReq.Header.Set("Authorization", "Bearer "+loginPayload.Data.AccessToken)
	meResp, err := http.DefaultClient.Do(meReq)
	if err != nil {
		t.Fatal(err)
	}
	meResp.Body.Close()
	if meResp.StatusCode != http.StatusOK {
		t.Fatalf("me status = %d", meResp.StatusCode)
	}

	refreshBody, _ := json.Marshal(map[string]string{"refresh_token": loginPayload.Data.RefreshToken})
	refreshResp, err := http.Post(server.URL+"/api/v1/auth/refresh", "application/json", bytes.NewReader(refreshBody))
	if err != nil {
		t.Fatal(err)
	}
	defer refreshResp.Body.Close()
	if refreshResp.StatusCode != http.StatusOK {
		t.Fatalf("refresh status = %d", refreshResp.StatusCode)
	}
	var refreshPayload struct {
		Data struct {
			RefreshToken string `json:"refresh_token"`
		} `json:"data"`
	}
	if err := json.NewDecoder(refreshResp.Body).Decode(&refreshPayload); err != nil {
		t.Fatal(err)
	}

	logoutBody, _ := json.Marshal(map[string]string{"refresh_token": refreshPayload.Data.RefreshToken})
	logoutResp, err := http.Post(server.URL+"/api/v1/auth/logout", "application/json", bytes.NewReader(logoutBody))
	if err != nil {
		t.Fatal(err)
	}
	logoutResp.Body.Close()
	if logoutResp.StatusCode != http.StatusOK {
		t.Fatalf("logout status = %d", logoutResp.StatusCode)
	}

	replayResp, err := http.Post(server.URL+"/api/v1/auth/refresh", "application/json", bytes.NewReader(logoutBody))
	if err != nil {
		t.Fatal(err)
	}
	replayResp.Body.Close()
	if replayResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("replay status = %d", replayResp.StatusCode)
	}
}

func TestWorkerWorkflow_AssignedFarmOnly(t *testing.T) {
	server := harness.StartAPI(t)
	loginBody, _ := json.Marshal(map[string]string{"username": "worker", "password": "Worker123!"})
	loginResp, err := http.Post(server.URL+"/api/v1/auth/login", "application/json", bytes.NewReader(loginBody))
	if err != nil {
		t.Fatal(err)
	}
	defer loginResp.Body.Close()
	var loginPayload struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	if err := json.NewDecoder(loginResp.Body).Decode(&loginPayload); err != nil {
		t.Fatal(err)
	}

	farmsReq, _ := http.NewRequest(http.MethodGet, server.URL+"/api/v1/farms", nil)
	farmsReq.Header.Set("Authorization", "Bearer "+loginPayload.Data.AccessToken)
	farmsResp, err := http.DefaultClient.Do(farmsReq)
	if err != nil {
		t.Fatal(err)
	}
	farmsResp.Body.Close()
	if farmsResp.StatusCode != http.StatusOK {
		t.Fatalf("farms status = %d", farmsResp.StatusCode)
	}

	usersReq, _ := http.NewRequest(http.MethodGet, server.URL+"/api/v1/users", nil)
	usersReq.Header.Set("Authorization", "Bearer "+loginPayload.Data.AccessToken)
	usersResp, err := http.DefaultClient.Do(usersReq)
	if err != nil {
		t.Fatal(err)
	}
	usersResp.Body.Close()
	if usersResp.StatusCode != http.StatusForbidden {
		t.Fatalf("users status = %d", usersResp.StatusCode)
	}
}
