package entity

import "time"

// TransactionFilter - entity для передачи информации.
type TransactionFilter struct {
	From     *time.Time
	To       *time.Time
	Type     *string
	Category *string
	Limit    int
	Offset   int
}
