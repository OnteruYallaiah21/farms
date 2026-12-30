package pagination

import (
	"net/http"
	"strconv"

	"sri-renuka-dairy-api/internal/shared/constants"
)

type Params struct {
	Page     int
	PageSize int
	Offset   int
}

type Meta struct {
	Page         int `json:"page"`
	PageSize     int `json:"page_size"`
	TotalRecords int `json:"total_records"`
	TotalPages   int `json:"total_pages"`
}

func FromRequest(r *http.Request) Params {
	page := parsePositive(r.URL.Query().Get("page"), constants.DefaultPage)
	pageSize := parsePositive(r.URL.Query().Get("page_size"), constants.DefaultPageSize)
	if pageSize > constants.MaxPageSize {
		pageSize = constants.MaxPageSize
	}
	return Params{
		Page:     page,
		PageSize: pageSize,
		Offset:   (page - 1) * pageSize,
	}
}

func NewMeta(params Params, total int) Meta {
	totalPages := 0
	if params.PageSize > 0 {
		totalPages = (total + params.PageSize - 1) / params.PageSize
	}
	return Meta{
		Page:         params.Page,
		PageSize:     params.PageSize,
		TotalRecords: total,
		TotalPages:   totalPages,
	}
}

func parsePositive(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 {
		return fallback
	}
	return value
}
