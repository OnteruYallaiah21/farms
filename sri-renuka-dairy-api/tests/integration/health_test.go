package integration

import (
	"encoding/json"
	"net/http"
	"testing"

	"sri-renuka-dairy-api/tests/harness"
)

func TestHealthLive_OK(t *testing.T) {
	server := harness.StartAPI(t)
	resp, err := http.Get(server.URL + "/health/live")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestHealthReady_OK(t *testing.T) {
	server := harness.StartAPI(t)
	resp, err := http.Get(server.URL + "/health/ready")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var payload map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload["success"] != true {
		t.Fatalf("payload = %#v", payload)
	}
}
