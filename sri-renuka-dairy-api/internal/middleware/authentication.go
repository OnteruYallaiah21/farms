package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/platform/security"
	"sri-renuka-dairy-api/internal/shared/constants"
	"sri-renuka-dairy-api/internal/shared/response"
)

type Principal struct {
	UserID             uuid.UUID
	FarmID             uuid.UUID
	Username           string
	Role               string
	Status             string
	MustChangePassword bool
	Permissions        map[string]struct{}
}

type IdentityLoader interface {
	LoadPrincipal(ctx context.Context, userID uuid.UUID) (Principal, error)
}

func Authenticate(tokens *security.TokenManager, loader IdentityLoader) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" || !strings.HasPrefix(header, "Bearer ") {
				response.Error(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "Authentication required", nil)
				return
			}
			raw := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
			claims, err := tokens.ParseAccessToken(raw)
			if err != nil {
				response.Error(w, r, http.StatusUnauthorized, "INVALID_TOKEN", "Access token is invalid", nil)
				return
			}
			userID, err := uuid.Parse(claims.UserID)
			if err != nil {
				response.Error(w, r, http.StatusUnauthorized, "INVALID_TOKEN", "Access token is invalid", nil)
				return
			}
			principal, err := loader.LoadPrincipal(r.Context(), userID)
			if err != nil {
				response.Error(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "Authentication required", nil)
				return
			}
			if principal.Status != constants.StatusActive {
				response.Error(w, r, http.StatusUnauthorized, "ACCOUNT_DISABLED", "Account is disabled", nil)
				return
			}
			ctx := context.WithValue(r.Context(), constants.ContextPrincipal, principal)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(constants.ContextPrincipal).(Principal)
	return principal, ok
}
