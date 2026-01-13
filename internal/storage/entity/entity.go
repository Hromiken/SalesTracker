package entity

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Transaction struct {
	ID          uuid.UUID       `json:"id" db:"id"`
	Type        string          `json:"type" db:"type"`
	Amount      decimal.Decimal `json:"amount" db:"amount"`
	Date        time.Time       `json:"date" db:"date"`
	Category    string          `json:"category" db:"category"`
	Description string          `json:"description" db:"description"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}

type Analytics struct {
	Sum          decimal.Decimal
	Avg          decimal.Decimal
	Count        int
	Median       decimal.Decimal
	Percentile90 decimal.Decimal
}

type DailyStat struct {
	Date  time.Time       `json:"date"`
	Sum   decimal.Decimal `json:"sum"`
	Avg   decimal.Decimal `json:"avg"`
	Count int             `json:"count"`
}

type MonthlyStat struct {
	Month time.Time       `json:"month"`
	Sum   decimal.Decimal `json:"sum"`
	Avg   decimal.Decimal `json:"avg"`
	Count int             `json:"count"`
}

type CategoryStat struct {
	Category string          `json:"category"`
	Sum      decimal.Decimal `json:"sum"`
	Avg      decimal.Decimal `json:"avg"`
	Count    int             `json:"count"`
}
