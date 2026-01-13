package transactionService

import (
	"context"
	"salesTracker/internal/handler/dto/transaction"
	"salesTracker/internal/service"
	"salesTracker/internal/service/interfaces"
	"salesTracker/internal/service/validation"
	"salesTracker/internal/storage/entity"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/wb-go/wbf/zlog"
)

type TransactionService struct {
	repo interfaces.TransactionRepo
}

func NewTransactionService(repo interfaces.TransactionRepo) *TransactionService {
	return &TransactionService{repo: repo}
}

// CreateTransaction - создать транзакцию.
func (t *TransactionService) CreateTransaction(
	ctx context.Context,
	req transaction.CreateTransactionRequest,
) (transaction.CreateTransactionResponse, error) {

	logger := zlog.Logger

	tx, err := dtoCreateToEntity(req)
	if err != nil {
		logger.Error().Err(err).Msg("dtoCreateToEntity error")
		return transaction.CreateTransactionResponse{}, service.ErrConvertDTO
	}

	err = validation.ValidateTransaction(tx)
	if err != nil {
		logger.Error().Err(err).Msg("validation.ValidateTransaction error")
		return transaction.CreateTransactionResponse{}, err
	}

	result, err := t.repo.CreateTransaction(ctx, tx)
	if err != nil {
		logger.Error().Err(err).Msg("repo.CreateTransaction error")
		return transaction.CreateTransactionResponse{}, err
	}

	var response transaction.CreateTransactionResponse
	response.ID = result.ID.String()

	return response, nil
}

// GetTransactionByID - получить транзакцию.
func (t *TransactionService) GetTransactionByID(
	ctx context.Context,
	req transaction.GetTransactionRequest,
) (transaction.GetTransactionResponse, error) {

	logger := zlog.Logger
	tx, err := uuidToEntity(req.ID)
	if err != nil {
		logger.Error().Err(err).Msg("dtoGetToEntity error")
		return transaction.GetTransactionResponse{}, err
	}

	result, err := t.repo.GetTransactionByID(ctx, tx)
	if err != nil {
		logger.Error().Err(err).Msg("repo.GetTransactionByID error")
		return transaction.GetTransactionResponse{}, err
	}

	var response transaction.GetTransactionResponse
	response.ID = result.ID.String()
	response.Description = result.Description
	response.CreatedAt = result.CreatedAt.String()
	response.Type = result.Type
	response.Category = result.Category
	response.Amount = result.Amount.String()

	return response, nil
}

// GetTransactionsByFilter - получить список транзакций по фильтру.
func (t *TransactionService) GetTransactionsByFilter(
	ctx context.Context,
	req transaction.GetTransactionsFilterRequest,
) ([]transaction.GetTransactionResponse, error) {

	logger := zlog.Logger

	filter, err := dtoFilterToService(req)
	if err != nil {
		logger.Error().Err(err).Msg("dtoFilterToService error")
		return nil, err
	}

	items, err := t.repo.GetTransactionsByFilter(ctx, filter)
	if err != nil {
		logger.Error().Err(err).Msg("repo.GetTransactionsByFilter error")
		return nil, err
	}

	response := make([]transaction.GetTransactionResponse, 0, len(items))
	for _, tx := range items {
		response = append(response, transaction.GetTransactionResponse{
			ID:          tx.ID.String(),
			Type:        tx.Type,
			Amount:      tx.Amount.String(),
			Date:        tx.Date.Format(time.RFC3339),
			Category:    tx.Category,
			Description: tx.Description,
			CreatedAt:   tx.CreatedAt.Format(time.RFC3339),
		})
	}

	return response, nil
}

// DeleteTransactionByID - удалить транзакцию по id.
func (t *TransactionService) DeleteTransactionByID(
	ctx context.Context,
	req transaction.DeleteTransactionRequest,
) error {

	logger := zlog.Logger

	tx, err := uuidToEntity(req.ID)
	if err != nil {
		logger.Error().Err(err).Msg("dtoDeleteToEntity error")
		return service.ErrConvertDTO
	}

	_, err = t.repo.DeleteTransaction(ctx, tx)
	if err != nil {
		logger.Error().Err(err).Msg("repo.DeleteTransaction error")
		return err
	}

	logger.Info().Msg("delete transaction success")
	return nil
}

// UpdateTransactionByID - обновить все поля (PUT) транзакции по ID.
func (t *TransactionService) UpdateTransactionByID(
	ctx context.Context,
	req transaction.UpdateTransactionRequest,
) error {

	logger := zlog.Logger

	tx, err := dtoPutUpdateToEntity(req)
	if err != nil {
		logger.Error().Err(err).Msg("dtoPutUpdateToEntity error")
		return service.ErrConvertDTO
	}

	err = validation.ValidateTransaction(tx)
	if err != nil {
		logger.Error().Err(err).Msg("validation.ValidateTransaction error")
		return err
	}

	_, err = t.repo.UpdateTransaction(ctx, tx)
	if err != nil {
		logger.Error().Err(err).Msg("repo.UpdateTransaction error")
		return err
	}

	logger.Info().Msg("update transaction success")
	return nil
}

// PatchTransactionByID - обновить часть полей (PATCH) транзакции по ID.
func (t *TransactionService) PatchTransactionByID(
	ctx context.Context,
	req transaction.PatchTransactionRequest,
) error {
	logger := zlog.Logger

	tx, err := uuidToEntity(req.ID)
	if err != nil {
		logger.Error().Err(err).Msg("uuidToEntity error")
		return service.ErrConvertDTO
	}

	existing, err := t.repo.GetTransactionByID(ctx, tx)
	if err != nil {
		return err
	}

	if req.Type != nil {
		existing.Type = *req.Type
	}

	if req.Category != nil {
		existing.Category = *req.Category
	}

	if req.Description != nil {
		existing.Description = *req.Description
	}

	if req.Amount != nil {
		amount, errConvert := decimal.NewFromString(*req.Amount)
		if errConvert != nil {
			return service.ErrConvertAmount
		}
		existing.Amount = amount
	}

	if req.Date != nil {
		date, errTime := time.Parse(time.RFC3339, *req.Date)
		if errTime != nil {
			return service.ErrConvertDate
		}
		existing.Date = date
	}

	err = validation.ValidateTransaction(existing)
	if err != nil {
		return err
	}

	_, err = t.repo.UpdateTransaction(ctx, existing)
	if err != nil {
		logger.Error().Err(err).Msg("repo.UpdateTransaction error")
		return err
	}

	logger.Info().Msg("patch transaction success")
	return nil
}

// ExportTransactions - CSV.
func (t *TransactionService) ExportTransactions(
	ctx context.Context,
	req transaction.GetTransactionsFilterRequest,
) ([]transaction.GetTransactionResponse, error) {

	logger := zlog.Logger

	filter, err := dtoFilterToService(req)
	if err != nil {
		logger.Error().Err(err).Msg("dtoFilterToService error")
		return nil, err
	}

	filter.Offset = 0

	items, err := t.repo.GetTransactionsByFilter(ctx, filter)
	if err != nil {
		logger.Error().Err(err).Msg("repo.GetTransactionsByFilter error")
		return nil, err
	}

	response := make([]transaction.GetTransactionResponse, 0, len(items))
	for _, tx := range items {
		response = append(response, transaction.GetTransactionResponse{
			ID:          tx.ID.String(),
			Type:        tx.Type,
			Amount:      tx.Amount.String(),
			Date:        tx.Date.Format(time.RFC3339),
			Category:    tx.Category,
			Description: tx.Description,
			CreatedAt:   tx.CreatedAt.Format(time.RFC3339),
		})
	}
	return response, nil
}

func dtoCreateToEntity(req transaction.CreateTransactionRequest) (*entity.Transaction, error) {
	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return nil, service.ErrConvertAmount
	}

	date, err := time.Parse(time.RFC3339, req.Date)
	if err != nil {
		return nil, service.ErrConvertDate
	}

	var result entity.Transaction
	result.Category = req.Category
	result.Description = req.Description
	result.Date = date
	result.Type = req.Type
	result.Amount = amount

	return &result, nil
}

func dtoPutUpdateToEntity(req transaction.UpdateTransactionRequest) (*entity.Transaction, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, service.ErrConvertDTO
	}

	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return nil, service.ErrConvertAmount
	}

	date, err := time.Parse(time.RFC3339, req.Date)
	if err != nil {
		return nil, service.ErrConvertDate
	}

	var result entity.Transaction
	result.ID = id
	result.Category = req.Category
	result.Type = req.Type
	result.Amount = amount
	result.Date = date

	return &result, nil
}

func dtoFilterToService(req transaction.GetTransactionsFilterRequest) (*entity.TransactionFilter, error) {
	filter := &entity.TransactionFilter{
		Limit:  50,
		Offset: 0,
	}

	if req.From != nil {
		t, err := time.Parse(time.RFC3339, *req.From)
		if err != nil {
			return nil, service.ErrConvertDate
		}
		filter.From = &t
	}

	if req.To != nil {
		t, err := time.Parse(time.RFC3339, *req.To)
		if err != nil {
			return nil, service.ErrConvertDate
		}
		filter.To = &t
	}

	filter.Type = req.Type
	filter.Category = req.Category

	if req.Limit != nil {
		filter.Limit = *req.Limit
	}

	if req.Offset != nil {
		filter.Offset = *req.Offset
	}

	return filter, nil
}

func uuidToEntity(req string) (*entity.Transaction, error) {
	var result entity.Transaction
	id, err := uuid.Parse(req)
	if err != nil {
		return nil, service.ErrConvertDTO
	}
	result.ID = id

	return &result, nil
}
