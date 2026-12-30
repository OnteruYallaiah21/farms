package auth

import (
	"testing"

	"sri-renuka-dairy-api/internal/shared/validation"
)

func TestLoginRequest_Validation(t *testing.T) {
	tests := []struct {
		name    string
		req     LoginRequest
		wantErr bool
	}{
		{name: "valid username", req: LoginRequest{Username: "admin", Password: "Admin123!"}},
		{name: "valid email", req: LoginRequest{Email: "admin@sri-renuka.local", Password: "Admin123!"}},
		{name: "missing login id", req: LoginRequest{Password: "Admin123!"}, wantErr: false},
		{name: "short password", req: LoginRequest{Username: "admin", Password: "short"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validation.Struct(tt.req)
			if tt.wantErr && err == nil {
				t.Fatal("expected validation error")
			}
			if !tt.wantErr && err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRefreshRequest_RequiresToken(t *testing.T) {
	if err := validation.Struct(RefreshRequest{}); err == nil {
		t.Fatal("expected validation error")
	}
}
