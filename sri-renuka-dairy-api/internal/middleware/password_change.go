package middleware

import (
	"net/http"

	"sri-renuka-dairy-api/internal/shared/response"
)

func pathAllowsPasswordChangePending(path string) bool {
	switch path {
	case "/api/v1/auth/me", "/api/v1/auth/change-password", "/api/v1/auth/logout":
		return true
	default:
		return false
	}
}

// RequirePasswordChanged blocks protected routes until a temporary password is replaced.
func RequirePasswordChanged() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if pathAllowsPasswordChangePending(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}
			principal, ok := PrincipalFromContext(r.Context())
			if !ok || !principal.MustChangePassword {
				next.ServeHTTP(w, r)
				return
			}
			response.Error(
				w,
				r,
				http.StatusForbidden,
				"PASSWORD_CHANGE_REQUIRED",
				"Set a new password before using the application",
				nil,
			)
		})
	}
}
