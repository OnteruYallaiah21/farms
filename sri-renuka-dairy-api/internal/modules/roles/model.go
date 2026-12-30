package roles

import "github.com/google/uuid"

type Role struct {
	ID          uuid.UUID
	Name        string
	Description string
}

type Permission struct {
	ID          uuid.UUID
	Code        string
	Description string
}
