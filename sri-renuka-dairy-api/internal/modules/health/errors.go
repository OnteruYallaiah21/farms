package health

import apperrors "sri-renuka-dairy-api/internal/shared/errors"

var (
	ErrHoldNotFound     = apperrors.ErrNotFound
	ErrAnimalNotFound   = apperrors.ErrNotFound
	ErrActiveHoldExists = apperrors.New(409, "ACTIVE_HOLD_EXISTS", "This animal already has an active hold of this kind", apperrors.ErrConflict)
	ErrHoldNotActive    = apperrors.New(409, "HOLD_NOT_ACTIVE", "Only an active hold can be released", apperrors.ErrConflict)
)
