package farms

import apperrors "sri-renuka-dairy-api/internal/shared/errors"

var (
	ErrFarmNotFound      = apperrors.ErrNotFound
	ErrFarmAlreadyExists = apperrors.ErrAlreadyExists
	ErrFarmAccessDenied  = apperrors.ErrPermissionDenied
	ErrStaleFarmVersion  = apperrors.ErrConflict
)
