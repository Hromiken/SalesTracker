package interfaces

import (
	"context"
	"salesTracker/internal/storage/entity"
	"time"
)

type AnalyticsRepo interface {
	GetSummary(ctx context.Context, from, to time.Time, txType *string) (*entity.Analytics, error)
	GetDailyStats(ctx context.Context, from, to time.Time, txType *string) ([]entity.DailyStat, error)
	GetMonthlyStats(ctx context.Context, from, to time.Time, txType *string) ([]entity.MonthlyStat, error)
	GetCategoryStats(ctx context.Context, from, to time.Time, txType *string) ([]entity.CategoryStat, error)
}

type TransactionRepo interface {
	CreateTransaction(ctx context.Context, transaction *entity.Transaction) (*entity.Transaction, error)
	GetTransactionByID(ctx context.Context, transaction *entity.Transaction) (*entity.Transaction, error)
	GetTransactionsByFilter(ctx context.Context, filter *entity.TransactionFilter) ([]*entity.Transaction, error)
	UpdateTransaction(ctx context.Context, transaction *entity.Transaction) (*entity.Transaction, error)
	DeleteTransaction(ctx context.Context, transaction *entity.Transaction) (*entity.Transaction, error)
}
