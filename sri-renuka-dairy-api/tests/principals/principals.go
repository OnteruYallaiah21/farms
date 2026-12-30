package principals

import (
	"context"
	"net/http"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
	"sri-renuka-dairy-api/tests/testhelpers"
)

func WithPrincipal(principal middleware.Principal) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), constants.ContextPrincipal, principal)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func Admin() middleware.Principal {
	return middleware.Principal{
		UserID:   testhelpers.MustUUID("22222222-2222-2222-2222-222222222221"),
		FarmID:   testhelpers.MustUUID("11111111-1111-1111-1111-111111111111"),
		Username: "admin",
		Role:     constants.RoleAdmin,
		Status:   constants.StatusActive,
		Permissions: map[string]struct{}{
			constants.PermissionUsersManage: {},
			constants.PermissionUsersRead:   {},
			constants.PermissionFarmsManage: {},
			constants.PermissionFarmsRead:   {},
			constants.PermissionAuditRead:   {},
		},
	}
}

func Worker() middleware.Principal {
	return middleware.Principal{
		UserID:   testhelpers.MustUUID("22222222-2222-2222-2222-222222222223"),
		FarmID:   testhelpers.MustUUID("11111111-1111-1111-1111-111111111111"),
		Username: "worker",
		Role:     constants.RoleWorker,
		Status:   constants.StatusActive,
		Permissions: map[string]struct{}{
			constants.PermissionFarmsRead: {},
		},
	}
}
