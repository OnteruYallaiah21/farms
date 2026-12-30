package auth

import (
	"context"
	"testing"

	"sri-renuka-dairy-api/internal/shared/constants"
	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

func TestLogin_Success(t *testing.T) {
	service := newAuthService(t, activeAdmin(t), newMemRefreshRepo())
	got, err := service.Login(context.Background(), LoginRequest{Username: "admin", Password: "Admin123!"}, "req-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.AccessToken == "" || got.RefreshToken == "" || got.User.Username != "admin" {
		t.Fatalf("unexpected login response: %+v", got)
	}
}

func TestLogin_InvalidPassword(t *testing.T) {
	service := newAuthService(t, activeAdmin(t), newMemRefreshRepo())
	_, err := service.Login(context.Background(), LoginRequest{Username: "admin", Password: "Wrong123!"}, "req-1")
	if err != apperrors.ErrInvalidCredentials {
		t.Fatalf("err = %v", err)
	}
}

func TestLogin_DisabledAccount(t *testing.T) {
	user := activeAdmin(t)
	user.Status = constants.StatusDisabled
	service := newAuthService(t, user, newMemRefreshRepo())
	_, err := service.Login(context.Background(), LoginRequest{Username: "admin", Password: "Admin123!"}, "req-1")
	if err != apperrors.ErrAccountDisabled {
		t.Fatalf("err = %v", err)
	}
}

func TestRefresh_RotatesToken(t *testing.T) {
	refresh := newMemRefreshRepo()
	service := newAuthService(t, activeAdmin(t), refresh)
	login, err := service.Login(context.Background(), LoginRequest{Username: "admin", Password: "Admin123!"}, "req-1")
	if err != nil {
		t.Fatal(err)
	}
	rotated, err := service.Refresh(context.Background(), login.RefreshToken, "req-2")
	if err != nil {
		t.Fatal(err)
	}
	if rotated.RefreshToken == login.RefreshToken {
		t.Fatal("expected refresh token rotation")
	}
	if _, err := service.Refresh(context.Background(), login.RefreshToken, "req-3"); err != apperrors.ErrInvalidToken {
		t.Fatalf("replay err = %v", err)
	}
}

func TestLogout_RevokesRefreshToken(t *testing.T) {
	service := newAuthService(t, activeAdmin(t), newMemRefreshRepo())
	login, err := service.Login(context.Background(), LoginRequest{Username: "admin", Password: "Admin123!"}, "req-1")
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Logout(context.Background(), login.RefreshToken); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Refresh(context.Background(), login.RefreshToken, "req-2"); err != apperrors.ErrInvalidToken {
		t.Fatalf("err = %v", err)
	}
}

func TestMe_Success(t *testing.T) {
	user := activeAdmin(t)
	service := newAuthService(t, user, newMemRefreshRepo())
	got, err := service.Me(context.Background(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Username != "admin" {
		t.Fatalf("username = %s", got.Username)
	}
}
