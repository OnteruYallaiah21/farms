package audit

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/tests/principals"
)

func TestList_Unauthenticated(t *testing.T) {
	handler := NewHandler(NewService(&memRepo{}))
	req := httptest.NewRequest(http.MethodGet, "/audit-logs", nil)
	rec := httptest.NewRecorder()
	handler.List(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestList_Success(t *testing.T) {
	farmID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	repo := &memRepo{entries: []Entry{{ID: uuid.New(), FarmID: &farmID, Module: "auth", Action: "login", ResourceType: "session"}}}
	handler := NewHandler(NewService(repo))
	req := httptest.NewRequest(http.MethodGet, "/audit-logs", nil)
	req = req.WithContext(req.Context())
	principal := principals.Admin()
	handlerWithAuth := principals.WithPrincipal(principal)(http.HandlerFunc(handler.List))
	rec := httptest.NewRecorder()
	handlerWithAuth.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}
