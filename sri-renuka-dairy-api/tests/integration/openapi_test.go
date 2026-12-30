package integration

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"sri-renuka-dairy-api/tests/harness"
)

func TestOpenAPISpec_OK(t *testing.T) {
	server := harness.StartAPI(t)
	resp, err := http.Get(server.URL + "/docs/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "/api/v1/auth/login") {
		t.Fatal("openapi spec missing login path")
	}
}
