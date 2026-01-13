package handler

import (
	"encoding/csv"
	dto "salesTracker/internal/handler/dto"
	dtoTx "salesTracker/internal/handler/dto/transaction"

	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

// CreateTransaction - POST /transactions
func (h *Handler) CreateTransaction(c *ginext.Context) {
	var req dtoTx.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		zlog.Logger.Error().Err(err).Msg("bind json failed")
		dto.BadRequest(c, err)
		return
	}

	resp, err := h.transactionService.CreateTransaction(c.Request.Context(), req)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("CreateTransaction failed")
		dto.Internal(c, err)
		return
	}

	zlog.Logger.Info().Interface("transaction", resp).Msg("CreateTransaction success")
	dto.OK(c, resp)
}

// GetTransactionByID - GET /transactions/:id
func (h *Handler) GetTransactionByID(c *ginext.Context) {
	id := c.Param("id")

	req := dtoTx.GetTransactionRequest{ID: id}

	resp, err := h.transactionService.GetTransactionByID(c.Request.Context(), req)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("GetTransactionByID failed")
		dto.Internal(c, err)
		return
	}

	dto.OK(c, resp)
}

// GetTransactions - GET /transactions
func (h *Handler) GetTransactions(c *ginext.Context) {
	var req dtoTx.GetTransactionsFilterRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		zlog.Logger.Error().Err(err).Msg("bind query failed")
		dto.BadRequest(c, err)
		return
	}

	resp, err := h.transactionService.GetTransactionsByFilter(c.Request.Context(), req)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("GetTransactions failed")
		dto.Internal(c, err)
		return
	}

	dto.OK(c, resp)
}

// UpdateTransaction - PUT /transactions/:id
func (h *Handler) UpdateTransaction(c *ginext.Context) {
	id := c.Param("id")

	var req dtoTx.UpdateTransactionRequest
	req.ID = id

	if err := c.ShouldBindJSON(&req); err != nil {
		dto.BadRequest(c, err)
		return
	}

	err := h.transactionService.UpdateTransactionByID(c.Request.Context(), req)
	if err != nil {
		dto.Internal(c, err)
		return
	}

	dto.OK(c, nil)
}

// PatchTransaction - PATCH /transactions/:id
func (h *Handler) PatchTransaction(c *ginext.Context) {
	id := c.Param("id")

	var req dtoTx.PatchTransactionRequest
	req.ID = id

	if err := c.ShouldBindJSON(&req); err != nil {
		dto.BadRequest(c, err)
		return
	}

	err := h.transactionService.PatchTransactionByID(c.Request.Context(), req)
	if err != nil {
		dto.Internal(c, err)
		return
	}

	dto.OK(c, nil)
}

// DeleteTransaction - DELETE /transactions/:id
func (h *Handler) DeleteTransaction(c *ginext.Context) {
	id := c.Param("id")

	req := dtoTx.DeleteTransactionRequest{ID: id}

	err := h.transactionService.DeleteTransactionByID(c.Request.Context(), req)
	if err != nil {
		dto.Internal(c, err)
		return
	}

	dto.OK(c, nil)
}

func (h *Handler) ExportTransactionsCSV(c *ginext.Context) {
	var req dtoTx.GetTransactionsFilterRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		dto.BadRequest(c, err)
		return
	}

	txs, err := h.transactionService.ExportTransactions(
		c.Request.Context(),
		req,
	)
	if err != nil {
		dto.Internal(c, err)
		return
	}

	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", "attachment; filename=transactions.csv")

	writer := csv.NewWriter(c.Writer)
	defer writer.Flush()

	// header
	_ = writer.Write([]string{
		"id", "type", "amount", "category", "date", "description", "created_at",
	})

	for _, t := range txs {
		_ = writer.Write([]string{
			t.ID,
			t.Type,
			t.Amount,
			t.Category,
			t.Date,
			t.Description,
			t.CreatedAt,
		})
	}
}
