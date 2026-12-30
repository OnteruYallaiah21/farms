package farms

import (
	"testing"

	"sri-renuka-dairy-api/internal/shared/validation"
)

func TestCreateFarmRequest_Validation(t *testing.T) {
	if err := validation.Struct(CreateFarmRequest{Name: "Sri Renuka Dairy", Code: "SRD"}); err != nil {
		t.Fatal(err)
	}
	if err := validation.Struct(CreateFarmRequest{Name: "A", Code: "SRD"}); err == nil {
		t.Fatal("expected short name to fail")
	}
}

func TestUpdateFarmRequest_InvalidStatus(t *testing.T) {
	status := "DELETED"
	req := UpdateFarmRequest{Status: &status, Version: 1}
	if err := validation.Struct(req); err == nil {
		t.Fatal("expected invalid status to fail")
	}
}
