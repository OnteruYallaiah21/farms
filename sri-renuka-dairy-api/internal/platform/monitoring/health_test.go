package monitoring

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLive_OK(t *testing.T) {
	health := NewHealth(nil)
	req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	rec := httptest.NewRecorder()
	health.Live(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}
