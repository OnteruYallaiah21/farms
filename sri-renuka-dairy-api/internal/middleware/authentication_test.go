package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/constants"
	"sri-renuka-dairy-api/tests/testhelpers"
)

type stubLoader struct {
	principal Principal
	err       error
}

func (s stubLoader) LoadPrincipal(context.Context, uuid.UUID) (Principal, error) {
	return s.principal, s.err
}

func TestAuthenticate_MissingToken(t *testing.T) {
	handler := Authenticate(testhelpers.TokenManager(t), stubLoader{})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/farms", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestAuthenticate_ValidToken(t *testing.T) {
	manager := testhelpers.TokenManager(t)
	principal := Principal{
		UserID:   uuid.MustParse("22222222-2222-2222-2222-222222222221"),
		FarmID:   uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		Username: "admin",
		Role:     constants.RoleAdmin,
		Status:   constants.StatusActive,
		Permissions: map[string]struct{}{
			constants.PermissionFarmsRead: {},
		},
	}
	token, _, err := manager.IssueAccessToken(principal.UserID.String(), principal.FarmID.String(), principal.Username, principal.Role)
	if err != nil {
		t.Fatal(err)
	}
	handler := Authenticate(manager, stubLoader{principal: principal})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok := PrincipalFromContext(r.Context())
		if !ok || got.Username != "admin" {
			t.Fatal("principal missing")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/farms", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestAuthenticate_DisabledAccount(t *testing.T) {
	manager := testhelpers.TokenManager(t)
	principal := Principal{
		UserID:   uuid.MustParse("22222222-2222-2222-2222-222222222221"),
		FarmID:   uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		Username: "admin",
		Role:     constants.RoleAdmin,
		Status:   constants.StatusActive,
		Permissions: map[string]struct{}{
			constants.PermissionFarmsRead: {},
		},
	}
	principal.Status = constants.StatusDisabled
	token, _, err := manager.IssueAccessToken(principal.UserID.String(), principal.FarmID.String(), principal.Username, principal.Role)
	if err != nil {
		t.Fatal(err)
	}
	handler := Authenticate(manager, stubLoader{principal: principal})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/farms", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
}
