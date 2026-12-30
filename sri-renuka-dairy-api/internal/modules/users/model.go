package users

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID                 uuid.UUID
	FarmID             uuid.UUID
	Username           string
	Email              string
	PasswordHash       string
	DisplayName        string
	Phone              *string
	Status             string
	Role               string
	MustChangePassword bool
	CreatedBy          *uuid.UUID
	CreatedAt          time.Time
	UpdatedBy          *uuid.UUID
	UpdatedAt          *time.Time
	Version            int
}
