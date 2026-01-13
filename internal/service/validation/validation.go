package validation

import (
	"salesTracker/internal/service"
	"salesTracker/internal/storage/entity"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

func ValidateTransaction(t *entity.Transaction) error {
	if t.Type == "" {
		return service.ErrEmptyType
	}

	if t.Type != "income" && t.Type != "expense" {
		return service.ErrInvalidType
	}

	if strings.TrimSpace(t.Category) == "" {
		return service.ErrEmptyCategory
	}

	if len(t.Category) > 255 {
		return service.ErrCategoryTooLong
	}

	if t.Description != "" && strings.TrimSpace(t.Description) == "" {
		return service.ErrInvalidDescription
	}

	if t.Amount.LessThanOrEqual(decimal.Zero) {
		return service.ErrAmountMustBePositive
	}

	if t.Amount.Exponent() < -2 {
		return service.ErrTooManyDecimals
	}

	if t.Date.IsZero() {
		return service.ErrEmptyDate
	}

	if t.Date.After(time.Now().Add(24 * time.Hour)) {
		return service.ErrDateInFuture
	}

	if t.Date.Before(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)) {
		return service.ErrDateTooOld
	}

	return nil
}
