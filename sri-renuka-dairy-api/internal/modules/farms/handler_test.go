package farms

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/tests/idempmem"
	"sri-renuka-dairy-api/tests/principals"
	"sri-renuka-dairy-api/tests/testhelpers"
)

func farmRouter(handler *Handler, principal middleware.Principal) http.Handler {
	r := chi.NewRouter()
	r.Use(principals.WithPrincipal(principal))
	RegisterRoutes(r, handler)
	return r
}

func TestListFarms_Success(t *testing.T) {
	repo := newMemFarmRepo()
	service := newFarmService(repo)
	principal := principals.Admin()
	if _, err := service.Create(nilContext(), principal.UserID, CreateFarmRequest{Name: "Sri Renuka Dairy", Code: "SRD"}, "req"); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/farms", nil)
	rec := httptest.NewRecorder()
	farmRouter(NewHandler(service, idempmem.Service(), 1<<20), principal).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestCreateFarm_WorkerDenied(t *testing.T) {
	handler := NewHandler(newFarmService(newMemFarmRepo()), idempmem.Service(), 1<<20)
	req := testhelpers.JSONRequestWithKey(t, http.MethodPost, "/farms", "farm-create-01", map[string]string{"name": "North Farm", "code": "NORTH"})
	rec := httptest.NewRecorder()
	farmRouter(handler, principals.Worker()).ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestCreateFarm_AdminSuccess(t *testing.T) {
	handler := NewHandler(newFarmService(newMemFarmRepo()), idempmem.Service(), 1<<20)
	req := testhelpers.JSONRequestWithKey(t, http.MethodPost, "/farms", "farm-create-01", map[string]string{"name": "North Farm", "code": "NORTH"})
	rec := httptest.NewRecorder()
	farmRouter(handler, principals.Admin()).ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestGetFarm_InvalidID(t *testing.T) {
	handler := NewHandler(newFarmService(newMemFarmRepo()), idempmem.Service(), 1<<20)
	req := httptest.NewRequest(http.MethodGet, "/farms/not-a-uuid", nil)
	rec := httptest.NewRecorder()
	farmRouter(handler, principals.Admin()).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}
