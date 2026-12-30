package users

import "time"

type UserResponse struct {
	ID                 string     `json:"id"`
	FarmID             string     `json:"farm_id"`
	Username           string     `json:"username"`
	Email              string     `json:"email"`
	DisplayName        string     `json:"display_name"`
	Phone              *string    `json:"phone,omitempty"`
	Status             string     `json:"status"`
	Role               string     `json:"role"`
	MustChangePassword bool       `json:"must_change_password"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          *time.Time `json:"updated_at,omitempty"`
	Version            int        `json:"version"`
}

func ToResponse(user User) UserResponse {
	return UserResponse{
		ID:                 user.ID.String(),
		FarmID:             user.FarmID.String(),
		Username:           user.Username,
		Email:              user.Email,
		DisplayName:        user.DisplayName,
		Phone:              user.Phone,
		Status:             user.Status,
		Role:               user.Role,
		MustChangePassword: user.MustChangePassword,
		CreatedAt:          user.CreatedAt.UTC(),
		UpdatedAt:          user.UpdatedAt,
		Version:            user.Version,
	}
}
