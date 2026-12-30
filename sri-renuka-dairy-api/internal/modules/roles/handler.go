package roles

import (
	"net/http"

	"sri-renuka-dairy-api/internal/shared/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := h.service.ListRoles(r.Context())
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	data := make([]RoleResponse, 0, len(roles))
	for _, role := range roles {
		data = append(data, ToRoleResponse(role))
	}
	response.JSON(w, r, http.StatusOK, "Roles retrieved", data)
}

func (h *Handler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	permissions, err := h.service.ListPermissions(r.Context())
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	data := make([]PermissionResponse, 0, len(permissions))
	for _, permission := range permissions {
		data = append(data, ToPermissionResponse(permission))
	}
	response.JSON(w, r, http.StatusOK, "Permissions retrieved", data)
}
