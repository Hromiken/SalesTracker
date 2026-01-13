package handler

import (
	"fmt"
	"salesTracker/internal/handler/interfaces"

	"github.com/google/uuid"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

type Handler struct {
	transactionService interfaces.TransactionService
	analyticsService   interfaces.AnalyticService
}

func NewHandler(
	transactionService interfaces.TransactionService,
	analyticsService interfaces.AnalyticService,
) *Handler {
	return &Handler{
		transactionService: transactionService,
		analyticsService:   analyticsService,
	}
}

func parseUUIDParam(c *ginext.Context, param string) (uuid.UUID, error) {
	idStr := c.Param(param)
	id, err := uuid.Parse(idStr)
	if err != nil {
		zlog.Logger.Error().Err(err).Interface(param, idStr).Msg("failed to parse UUID")
		return uuid.Nil, fmt.Errorf("invalid %s", param)
	}

	if id == uuid.Nil {
		zlog.Logger.Warn().Interface(param, id).Msg("missing UUID")
		return uuid.Nil, fmt.Errorf("missing %s", param)
	}

	return id, nil
}
