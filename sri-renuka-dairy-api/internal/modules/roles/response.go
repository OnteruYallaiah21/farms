package roles

type RoleResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type PermissionResponse struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

func ToRoleResponse(role Role) RoleResponse {
	return RoleResponse{ID: role.ID.String(), Name: role.Name, Description: role.Description}
}

func ToPermissionResponse(permission Permission) PermissionResponse {
	return PermissionResponse{ID: permission.ID.String(), Code: permission.Code, Description: permission.Description}
}
