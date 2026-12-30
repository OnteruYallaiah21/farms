package users

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
	"sri-renuka-dairy-api/tests/idempmem"
	"sri-renuka-dairy-api/tests/principals"
	"sri-renuka-dairy-api/tests/testhelpers"
)

func userRouter(handler *Handler, principal middleware.Principal) http.Handler {
	r := chi.NewRouter()
	r.Use(principals.WithPrincipal(principal))
	RegisterRoutes(r, handler)
	return r
}

func seedAdmin(repo *memUserRepo) User {
	admin := principals.Admin()
	user := User{
		ID:          admin.UserID,
		FarmID:      admin.FarmID,
		Username:    "admin",
		Email:       "admin@sri-renuka.local",
		DisplayName: "Farm Admin",
		Status:      constants.StatusActive,
		Role:        constants.RoleAdmin,
		CreatedAt:   time.Now().UTC(),
		Version:     1,
	}
	repo.users[user.ID] = user
	return user
}

func TestListUsers_AdminSuccess(t *testing.T) {
	repo := newMemUserRepo()
	seedAdmin(repo)
	handler := NewHandler(newUserService(repo), idempmem.Service(), 1<<20)
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rec := httptest.NewRecorder()
	userRouter(handler, principals.Admin()).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	payload := testhelpers.DecodeBody(t, rec)
	if payload["success"] != true {
		t.Fatalf("payload = %#v", payload)
	}
}

func TestListUsers_WorkerDenied(t *testing.T) {
	handler := NewHandler(newUserService(newMemUserRepo()), idempmem.Service(), 1<<20)
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rec := httptest.NewRecorder()
	userRouter(handler, principals.Worker()).ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestCreateUser_AdminSuccess(t *testing.T) {
	handler := NewHandler(newUserService(newMemUserRepo()), idempmem.Service(), 1<<20)
	req := testhelpers.JSONRequestWithKey(t, http.MethodPost, "/users", "user-create-01", map[string]string{
		"email":        "nightshift@sri-renuka.local",
		"username":     "nightshift",
		"password":     "Worker123!",
		"display_name": "Night Shift",
		"phone":        "9876543210",
		"role":         "WORKER",
	})
	rec := httptest.NewRecorder()
	userRouter(handler, principals.Admin()).ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), `"password":`) || strings.Contains(rec.Body.String(), "Worker123!") {
		t.Fatal("password leaked in response")
	}
}

func TestCreateUser_InvalidRole(t *testing.T) {
	handler := NewHandler(newUserService(newMemUserRepo()), idempmem.Service(), 1<<20)
	req := testhelpers.JSONRequest(t, http.MethodPost, "/users", map[string]string{
		"username":     "nightshift",
		"password":     "Worker123!",
		"display_name": "Night Shift",
		"role":         "SUPERVISOR",
	})
	rec := httptest.NewRecorder()
	userRouter(handler, principals.Admin()).ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestGetUser_InvalidID(t *testing.T) {
	handler := NewHandler(newUserService(newMemUserRepo()), idempmem.Service(), 1<<20)
	req := httptest.NewRequest(http.MethodGet, "/users/bad-id", nil)
	rec := httptest.NewRecorder()
	userRouter(handler, principals.Admin()).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestGetUser_SelfAllowed(t *testing.T) {
	repo := newMemUserRepo()
	worker := principals.Worker()
	repo.users[worker.UserID] = User{
		ID: worker.UserID, FarmID: worker.FarmID, Username: "worker", DisplayName: "Dairy staff",
		Status: constants.StatusActive, Role: constants.RoleWorker, CreatedAt: time.Now().UTC(), Version: 1,
	}
	handler := NewHandler(newUserService(repo), idempmem.Service(), 1<<20)
	req := httptest.NewRequest(http.MethodGet, "/users/"+worker.UserID.String(), nil)
	rec := httptest.NewRecorder()
	userRouter(handler, worker).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestUpdateUser_CannotChangeOwnRole(t *testing.T) {
	repo := newMemUserRepo()
	admin := seedAdmin(repo)
	service := newUserService(repo)
	role := "WORKER"
	_, err := service.Update(context.Background(), principals.Admin(), admin.ID, UpdateUserRequest{Role: &role, Version: 1}, "req")
	if err != ErrCannotChangeOwnRole {
		t.Fatalf("err = %v", err)
	}
}
