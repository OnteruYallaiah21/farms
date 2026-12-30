package roles

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListRoles_Success(t *testing.T) {
	handler := NewHandler(NewService(memRepo{}))
	req := httptest.NewRequest(http.MethodGet, "/roles", nil)
	rec := httptest.NewRecorder()
	handler.ListRoles(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestListPermissions_Success(t *testing.T) {
	handler := NewHandler(NewService(memRepo{}))
	req := httptest.NewRequest(http.MethodGet, "/permissions", nil)
	rec := httptest.NewRecorder()
	handler.ListPermissions(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}
