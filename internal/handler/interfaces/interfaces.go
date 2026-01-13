package interfaces

import (
	"context"
	dtoAnalytic "salesTracker/internal/handler/dto/analytic"
	"salesTracker/internal/handler/dto/transaction"
)

type TransactionService interface {
	CreateTransaction(
		ctx context.Context,
		req transaction.CreateTransactionRequest,
	) (transaction.CreateTransactionResponse, error)

	GetTransactionByID(
		ctx context.Context,
		req transaction.GetTransactionRequest,
	) (transaction.GetTransactionResponse, error)

	GetTransactionsByFilter(
		ctx context.Context,
		req transaction.GetTransactionsFilterRequest,
	) ([]transaction.GetTransactionResponse, error)

	ExportTransactions(
		ctx context.Context,
		req transaction.GetTransactionsFilterRequest,
	) ([]transaction.GetTransactionResponse, error)

	UpdateTransactionByID(ctx context.Context, req transaction.UpdateTransactionRequest) error

	PatchTransactionByID(ctx context.Context, req transaction.PatchTransactionRequest) error

	DeleteTransactionByID(ctx context.Context, req transaction.DeleteTransactionRequest) error
}

type AnalyticService interface {
	GetSummary(ctx context.Context, req dtoAnalytic.GetAnalyticsRequest) (*dtoAnalytic.SummaryResponse, error)

	GetDailyStats(ctx context.Context, req dtoAnalytic.GetAnalyticsRequest) ([]dtoAnalytic.DailyStatResponse, error)

	GetMonthlyStats(ctx context.Context, req dtoAnalytic.GetAnalyticsRequest) ([]dtoAnalytic.MonthlyStatResponse, error)

	GetCategoryStats(
		ctx context.Context,
		req dtoAnalytic.GetAnalyticsRequest,
	) ([]dtoAnalytic.CategoryStatResponse, error)
}
