package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/tests/principals"
	"sri-renuka-dairy-api/tests/testhelpers"
)

func TestLoginHandler_Success(t *testing.T) {
	handler := NewHandler(newAuthService(t, activeAdmin(t), newMemRefreshRepo()), 1<<20)
	r := chi.NewRouter()
	RegisterPublicRoutes(r, handler, middleware.NewRateLimiter(10, time.Minute))
	req := testhelpers.JSONRequest(t, http.MethodPost, "/auth/login", map[string]string{"username": "admin", "password": "Admin123!"})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestLoginHandler_InvalidJSON(t *testing.T) {
	handler := NewHandler(newAuthService(t, activeAdmin(t), newMemRefreshRepo()), 1<<20)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.Login(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestLoginHandler_ValidationFailure(t *testing.T) {
	handler := NewHandler(newAuthService(t, activeAdmin(t), newMemRefreshRepo()), 1<<20)
	req := testhelpers.JSONRequest(t, http.MethodPost, "/auth/login", map[string]string{"username": "ad", "password": "short"})
	rec := httptest.NewRecorder()
	handler.Login(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestMeHandler_Success(t *testing.T) {
	user := activeAdmin(t)
	handler := NewHandler(newAuthService(t, user, newMemRefreshRepo()), 1<<20)
	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	rec := httptest.NewRecorder()
	principals.WithPrincipal(principals.Admin())(http.HandlerFunc(handler.Me)).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestMeHandler_Unauthenticated(t *testing.T) {
	handler := NewHandler(newAuthService(t, activeAdmin(t), newMemRefreshRepo()), 1<<20)
	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	rec := httptest.NewRecorder()
	handler.Me(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
}
