package entity

import "errors"

var (
	ErrTransactionNotFound = errors.New("transaction not found")
	ErrNoArrowsAffected    = errors.New("no Arrows affected")
)
