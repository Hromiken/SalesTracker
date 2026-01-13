package service

import "errors"

var (
	ErrInvalidType = errors.New("invalid transaction type")
	ErrEmptyType   = errors.New("type is required")

	ErrConvertAmount = errors.New("err convert amount")
	ErrConvertDate   = errors.New("err convert date")
	ErrConvertDTO    = errors.New("err convert dto")

	ErrAmountMustBePositive = errors.New("amount must be positive")
	ErrTooManyDecimals      = errors.New("too many decimals")

	ErrInvalidDescription = errors.New("invalid description")

	ErrEmptyCategory   = errors.New("err empty category")
	ErrCategoryTooLong = errors.New("err category too long")

	ErrValidationDate = errors.New("err validation date")
	ErrEmptyDate      = errors.New("err empty date")
	ErrDateInFuture   = errors.New("err date is in the future")
	ErrDateTooOld     = errors.New("err date is too old")
)
