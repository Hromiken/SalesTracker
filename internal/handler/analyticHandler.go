package handler

import (
	dto "salesTracker/internal/handler/dto"
	dtoAnalytics "salesTracker/internal/handler/dto/analytic"

	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

// GetAnalyticsSummary - GET /analytics/summary
func (h *Handler) GetAnalyticsSummary(c *ginext.Context) {
	var req dtoAnalytics.GetAnalyticsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		zlog.Logger.Error().Err(err).Msg("bind query failed")
		dto.BadRequest(c, err)
		return
	}

	result, err := h.analyticsService.GetSummary(c.Request.Context(), req)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("GetSummary failed")
		dto.Internal(c, err)
		return
	}

	zlog.Logger.Info().
		Interface("result", result).
		Msg("GetAnalyticsSummary success")

	dto.OK(c, result)
}

// GetAnalyticsDaily - GET /analytics/daily
func (h *Handler) GetAnalyticsDaily(c *ginext.Context) {
	var req dtoAnalytics.GetAnalyticsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		zlog.Logger.Error().Err(err).Msg("bind query failed")
		dto.BadRequest(c, err)
		return
	}

	result, err := h.analyticsService.GetDailyStats(c.Request.Context(), req)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("GetDailyStats failed")
		dto.Internal(c, err)
		return
	}

	zlog.Logger.Info().
		Int("count", len(result)).
		Msg("GetAnalyticsDaily success")

	dto.OK(c, result)
}

// GetAnalyticsMonthly - GET /analytics/monthly
func (h *Handler) GetAnalyticsMonthly(c *ginext.Context) {
	var req dtoAnalytics.GetAnalyticsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		zlog.Logger.Error().Err(err).Msg("bind query failed")
		dto.BadRequest(c, err)
		return
	}

	result, err := h.analyticsService.GetMonthlyStats(c.Request.Context(), req)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("GetMonthlyStats failed")
		dto.Internal(c, err)
		return
	}

	zlog.Logger.Info().
		Int("count", len(result)).
		Msg("GetAnalyticsMonthly success")

	dto.OK(c, result)
}

// GetAnalyticsByCategory - GET /analytics/categories
func (h *Handler) GetAnalyticsByCategory(c *ginext.Context) {
	var req dtoAnalytics.GetAnalyticsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		zlog.Logger.Error().Err(err).Msg("bind query failed")
		dto.BadRequest(c, err)
		return
	}

	result, err := h.analyticsService.GetCategoryStats(c.Request.Context(), req)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("GetCategoryStats failed")
		dto.Internal(c, err)
		return
	}

	zlog.Logger.Info().
		Int("count", len(result)).
		Msg("GetAnalyticsByCategory success")

	dto.OK(c, result)
}
