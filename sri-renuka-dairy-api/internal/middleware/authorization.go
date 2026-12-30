package middleware

import (
	"net/http"

	"sri-renuka-dairy-api/internal/shared/response"
)

func RequirePermission(permission string) func(http.Handler) http.Handler {
	return RequireAnyPermission(permission)
}

func RequireAnyPermission(permissions ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := PrincipalFromContext(r.Context())
			if !ok {
				response.Error(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "Authentication required", nil)
				return
			}
			for _, permission := range permissions {
				if _, allowed := principal.Permissions[permission]; allowed {
					next.ServeHTTP(w, r)
					return
				}
			}
			response.Error(w, r, http.StatusForbidden, "PERMISSION_DENIED", "Permission denied", nil)
		})
	}
}

func HasPermission(principal Principal, permission string) bool {
	_, allowed := principal.Permissions[permission]
	return allowed
}
