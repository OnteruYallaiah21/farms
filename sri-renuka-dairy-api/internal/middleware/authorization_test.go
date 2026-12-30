package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/constants"
)

func TestRequirePermission_Denied(t *testing.T) {
	handler := RequirePermission(constants.PermissionUsersManage)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	principal := Principal{
		UserID:      uuid.New(),
		FarmID:      uuid.New(),
		Role:        constants.RoleWorker,
		Status:      constants.StatusActive,
		Permissions: map[string]struct{}{constants.PermissionFarmsRead: {}},
	}
	req = req.WithContext(context.WithValue(req.Context(), constants.ContextPrincipal, principal))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

func TestRequirePermission_Allowed(t *testing.T) {
	handler := RequirePermission(constants.PermissionUsersManage)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	principal := Principal{
		UserID:      uuid.New(),
		FarmID:      uuid.New(),
		Role:        constants.RoleAdmin,
		Status:      constants.StatusActive,
		Permissions: map[string]struct{}{constants.PermissionUsersManage: {}},
	}
	req = req.WithContext(context.WithValue(req.Context(), constants.ContextPrincipal, principal))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
}

func TestRequireAnyPermission_Allowed(t *testing.T) {
	handler := RequireAnyPermission(constants.PermissionExpensesCreate, constants.PermissionExpensesApprove)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/bills", nil)
	principal := Principal{
		UserID:      uuid.New(),
		FarmID:      uuid.New(),
		Role:        constants.RoleAdmin,
		Status:      constants.StatusActive,
		Permissions: map[string]struct{}{constants.PermissionExpensesApprove: {}},
	}
	req = req.WithContext(context.WithValue(req.Context(), constants.ContextPrincipal, principal))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
}
