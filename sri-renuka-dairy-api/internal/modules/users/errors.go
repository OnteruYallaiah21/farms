package users

import apperrors "sri-renuka-dairy-api/internal/shared/errors"

var (
	ErrUserNotFound        = apperrors.ErrNotFound
	ErrUsernameTaken       = apperrors.ErrAlreadyExists
	ErrEmailTaken          = apperrors.ErrAlreadyExists
	ErrCannotChangeOwnRole = apperrors.ErrPermissionDenied
	ErrStaleUserVersion    = apperrors.ErrConflict
	ErrInvalidPassword     = apperrors.ErrInvalidCredentials
)
