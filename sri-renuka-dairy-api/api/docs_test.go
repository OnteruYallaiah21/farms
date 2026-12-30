package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestDocsIndex_OK(t *testing.T) {
	router := chi.NewRouter()
	RegisterDocs(router)

	req := httptest.NewRequest(http.MethodGet, "/docs/", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "swagger-ui") {
		t.Fatal("docs page missing interactive API explorer")
	}
}

func TestOpenAPISpec_IncludesPhase1Paths(t *testing.T) {
	router := chi.NewRouter()
	RegisterDocs(router)

	req := httptest.NewRequest(http.MethodGet, "/docs/openapi.yaml", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, path := range []string{
		"/api/v1/auth/login",
		"/api/v1/farms",
		"/api/v1/users",
		"/api/v1/audit-logs",
		"/api/v1/animals",
		"/api/v1/animals/{id}/purchase",
		"/api/v1/milk-entries",
		"/api/v1/milk-entries/starts",
		"/api/v1/feed-entries",
		"/api/v1/bills",
		"/api/v1/bills/{id}/decisions",
		"/api/v1/day-closes",
	} {
		if !strings.Contains(body, path) {
			t.Fatalf("spec missing %s", path)
		}
	}
}

func TestDocsCatalog_OK(t *testing.T) {
	router := chi.NewRouter()
	RegisterDocs(router)

	req := httptest.NewRequest(http.MethodGet, "/docs/api-catalog.md", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "POST") || !strings.Contains(rec.Body.String(), "/api/v1/milk-entries") {
		t.Fatal("catalog missing designed milk entry route")
	}
}

func TestOpenAPISchema_RejectsPathTraversal(t *testing.T) {
	router := chi.NewRouter()
	RegisterDocs(router)

	req := httptest.NewRequest(http.MethodGet, "/docs/schemas/../openapi.yaml", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code == http.StatusOK {
		t.Fatal("path traversal must not return a document")
	}
}
