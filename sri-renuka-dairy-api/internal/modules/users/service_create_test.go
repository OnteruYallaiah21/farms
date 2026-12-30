package users

import (
	"context"
	"testing"

	"sri-renuka-dairy-api/tests/principals"
)

func TestCreateUser_Success(t *testing.T) {
	repo := newMemUserRepo()
	service := newUserService(repo)
	user, err := service.Create(context.Background(), principals.Admin(), CreateUserRequest{
		Email: "nightshift@sri-renuka.local", Username: "NightShift", Password: "Worker123!",
		DisplayName: "Night Shift", Phone: "9876543210", Role: "WORKER",
	}, "req-1")
	if err != nil {
		t.Fatal(err)
	}
	if user.Username != "nightshift" {
		t.Fatalf("username = %s", user.Username)
	}
	if !user.MustChangePassword {
		t.Fatal("expected temporary password flag")
	}
	if user.PasswordHash == "" || user.PasswordHash == "Worker123!" {
		t.Fatal("password was not hashed")
	}
}

func TestCreateUser_DuplicateUsername(t *testing.T) {
	repo := newMemUserRepo()
	service := newUserService(repo)
	req := CreateUserRequest{
		Email: "nightshift@sri-renuka.local", Username: "nightshift", Password: "Worker123!",
		DisplayName: "Night Shift", Phone: "9876543210", Role: "WORKER",
	}
	if _, err := service.Create(context.Background(), principals.Admin(), req, "req-1"); err != nil {
		t.Fatal(err)
	}
	dup := req
	dup.Email = "other@sri-renuka.local"
	if _, err := service.Create(context.Background(), principals.Admin(), dup, "req-2"); err != ErrUsernameTaken {
		t.Fatalf("err = %v", err)
	}
}

func TestListUsers_FarmScoped(t *testing.T) {
	repo := newMemUserRepo()
	seedAdmin(repo)
	service := newUserService(repo)
	users, meta, err := service.List(context.Background(), principals.Admin().FarmID, paginationParams())
	if err != nil {
		t.Fatal(err)
	}
	if meta.TotalRecords != 1 || len(users) != 1 {
		t.Fatalf("got %d users", len(users))
	}
}
