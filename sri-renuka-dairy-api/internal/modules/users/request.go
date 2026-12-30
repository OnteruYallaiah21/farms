package users

type CreateUserRequest struct {
	Email       string `json:"email" validate:"required,email,max=254"`
	Username    string `json:"username" validate:"omitempty,min=3,max=100"`
	Password    string `json:"password" validate:"required,min=8,max=72"`
	DisplayName string `json:"display_name" validate:"required,min=2,max=200"`
	Phone       string `json:"phone" validate:"required,min=10,max=20"`
	Role        string `json:"role" validate:"required,oneof=ADMIN OPERATOR WORKER"`
}

type UpdateUserRequest struct {
	DisplayName *string `json:"display_name" validate:"omitempty,min=2,max=200"`
	Phone       *string `json:"phone" validate:"omitempty,min=10,max=20"`
	Status      *string `json:"status" validate:"omitempty,oneof=ACTIVE DISABLED"`
	Role        *string `json:"role" validate:"omitempty,oneof=ADMIN OPERATOR WORKER"`
	Version     int     `json:"version" validate:"required,min=1"`
}
