package users

import (
	"testing"

	"sri-renuka-dairy-api/internal/shared/validation"
)

func TestCreateUserRequest_Validation(t *testing.T) {
	valid := CreateUserRequest{
		Email: "nightshift@sri-renuka.local", Username: "nightshift", Password: "Worker123!",
		DisplayName: "Night Shift", Phone: "9876543210", Role: "WORKER",
	}
	if err := validation.Struct(valid); err != nil {
		t.Fatal(err)
	}
	invalidRole := valid
	invalidRole.Role = "SUPERVISOR"
	if err := validation.Struct(invalidRole); err == nil {
		t.Fatal("expected invalid role to fail")
	}
}

func TestUpdateUserRequest_RequiresVersion(t *testing.T) {
	if err := validation.Struct(UpdateUserRequest{}); err == nil {
		t.Fatal("expected version to be required")
	}
}
