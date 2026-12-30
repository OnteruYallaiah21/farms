package pagination

import (
	"net/http"
	"testing"
)

func TestFromRequest_DefaultsAndCaps(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "/api/v1/users?page=0&page_size=500", nil)
	if err != nil {
		t.Fatal(err)
	}
	got := FromRequest(req)
	if got.Page != 1 {
		t.Fatalf("page = %d, want 1", got.Page)
	}
	if got.PageSize != 100 {
		t.Fatalf("page_size = %d, want 100", got.PageSize)
	}
}

func TestNewMeta_TotalPages(t *testing.T) {
	meta := NewMeta(Params{Page: 2, PageSize: 20}, 45)
	if meta.TotalPages != 3 {
		t.Fatalf("total_pages = %d, want 3", meta.TotalPages)
	}
}
