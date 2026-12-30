package farms

import (
	"time"

	"github.com/google/uuid"
)

type Farm struct {
	ID        uuid.UUID
	Name      string
	Code      string
	Timezone  string
	Status    string
	CreatedBy *uuid.UUID
	CreatedAt time.Time
	UpdatedBy *uuid.UUID
	UpdatedAt *time.Time
	Version   int
}
