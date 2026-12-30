package farms

import "time"

type FarmResponse struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Code      string     `json:"code"`
	Timezone  string     `json:"timezone"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	Version   int        `json:"version"`
}

func ToResponse(farm Farm) FarmResponse {
	return FarmResponse{
		ID:        farm.ID.String(),
		Name:      farm.Name,
		Code:      farm.Code,
		Timezone:  farm.Timezone,
		Status:    farm.Status,
		CreatedAt: farm.CreatedAt.UTC(),
		UpdatedAt: farm.UpdatedAt,
		Version:   farm.Version,
	}
}
