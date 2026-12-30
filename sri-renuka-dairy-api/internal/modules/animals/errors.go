package animals

import apperrors "sri-renuka-dairy-api/internal/shared/errors"

var (
	ErrAnimalNotFound       = apperrors.ErrNotFound
	ErrAnimalExists         = apperrors.ErrAlreadyExists
	ErrShedNotFound         = apperrors.ErrNotFound
	ErrPurchaseNotFound     = apperrors.ErrNotFound
	ErrPurchaseRequired     = apperrors.New(422, "VALIDATION_FAILED", "Purchase details are required for a purchased animal", apperrors.ErrValidation)
	ErrChangeRequestPending = apperrors.New(409, "CONFLICT", "This animal already has a pending correction request", apperrors.ErrConflict)
	ErrChangeRequestClosed  = apperrors.New(409, "CONFLICT", "This correction request is no longer pending", apperrors.ErrConflict)
	ErrInvalidMoney         = apperrors.New(422, "VALIDATION_FAILED", "Amount must be a positive rupee value", apperrors.ErrValidation)
	ErrInvalidDate          = apperrors.New(422, "VALIDATION_FAILED", "Date is invalid", apperrors.ErrValidation)
	ErrAnimalNoLocked       = apperrors.New(409, "CONFLICT", "Animal number is permanent and cannot be changed", apperrors.ErrConflict)
)
