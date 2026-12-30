package users

import "sri-renuka-dairy-api/internal/shared/pagination"

func paginationParams() pagination.Params {
	return pagination.Params{Page: 1, PageSize: 20}
}
