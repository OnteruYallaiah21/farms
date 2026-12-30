package farms

type CreateFarmRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=200"`
	Code     string `json:"code" validate:"required,min=2,max=50"`
	Timezone string `json:"timezone" validate:"omitempty,max=64"`
}

type UpdateFarmRequest struct {
	Name     *string `json:"name" validate:"omitempty,min=2,max=200"`
	Timezone *string `json:"timezone" validate:"omitempty,max=64"`
	Status   *string `json:"status" validate:"omitempty,oneof=ACTIVE INACTIVE"`
	Version  int     `json:"version" validate:"required,min=1"`
}
