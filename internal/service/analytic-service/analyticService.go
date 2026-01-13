package analyticsService

import (
	"context"
	"salesTracker/internal/handler/dto/analytic"
	"salesTracker/internal/service"
	"salesTracker/internal/service/interfaces"
	"time"

	"github.com/wb-go/wbf/zlog"
)

type AnalyticService struct {
	repo interfaces.AnalyticsRepo
}

func NewAnalyticService(repo interfaces.AnalyticsRepo) *AnalyticService {
	return &AnalyticService{repo: repo}
}

// GetSummary
func (s *AnalyticService) GetSummary(
	ctx context.Context,
	req analytic.GetAnalyticsRequest,
) (*analytic.SummaryResponse, error) {

	logger := zlog.Logger

	from, to, txType, err := parseAnalyticsParams(req)
	if err != nil {
		logger.Error().Err(err).Msg("parseAnalyticsParams error")
		return nil, err
	}

	res, err := s.repo.GetSummary(ctx, from, to, txType)
	if err != nil {
		logger.Error().Err(err).Msg("repo.GetSummary error")
		return nil, err
	}

	return &analytic.SummaryResponse{
		Sum:          res.Sum.String(),
		Avg:          res.Avg.String(),
		Count:        res.Count,
		Median:       res.Median.String(),
		Percentile90: res.Percentile90.String(),
	}, nil
}

// GetDailyStats
func (s *AnalyticService) GetDailyStats(
	ctx context.Context,
	req analytic.GetAnalyticsRequest,
) ([]analytic.DailyStatResponse, error) {

	from, to, txType, err := parseAnalyticsParams(req)
	if err != nil {
		return nil, err
	}

	stats, err := s.repo.GetDailyStats(ctx, from, to, txType)
	if err != nil {
		return nil, err
	}

	result := make([]analytic.DailyStatResponse, 0, len(stats))
	for _, s := range stats {
		result = append(result, analytic.DailyStatResponse{
			Date:  s.Date.Format("2006-01-02"),
			Sum:   s.Sum.String(),
			Avg:   s.Avg.String(),
			Count: s.Count,
		})
	}

	return result, nil
}

// GetMonthlyStats
func (s *AnalyticService) GetMonthlyStats(
	ctx context.Context,
	req analytic.GetAnalyticsRequest,
) ([]analytic.MonthlyStatResponse, error) {

	from, to, txType, err := parseAnalyticsParams(req)
	if err != nil {
		return nil, err
	}

	stats, err := s.repo.GetMonthlyStats(ctx, from, to, txType)
	if err != nil {
		return nil, err
	}

	result := make([]analytic.MonthlyStatResponse, 0, len(stats))
	for _, m := range stats {
		result = append(result, analytic.MonthlyStatResponse{
			Month: m.Month.Format("2006-01"),
			Sum:   m.Sum.String(),
			Avg:   m.Avg.String(),
			Count: m.Count,
		})
	}

	return result, nil
}

// GetCategoryStats
func (s *AnalyticService) GetCategoryStats(
	ctx context.Context,
	req analytic.GetAnalyticsRequest,
) ([]analytic.CategoryStatResponse, error) {

	from, to, txType, err := parseAnalyticsParams(req)
	if err != nil {
		return nil, err
	}

	stats, err := s.repo.GetCategoryStats(ctx, from, to, txType)
	if err != nil {
		return nil, err
	}

	result := make([]analytic.CategoryStatResponse, 0, len(stats))
	for _, c := range stats {
		result = append(result, analytic.CategoryStatResponse{
			Category: c.Category,
			Sum:      c.Sum.String(),
			Avg:      c.Avg.String(),
			Count:    c.Count,
		})
	}

	return result, nil
}

func parseAnalyticsParams(
	req analytic.GetAnalyticsRequest,
) (time.Time, time.Time, *string, error) {

	if req.From.IsZero() || req.To.IsZero() {
		return time.Time{}, time.Time{}, nil, service.ErrEmptyDate
	}

	from := req.From.UTC()
	to := req.To.UTC().Add(23*time.Hour + 59*time.Minute + 59*time.Second)

	if from.After(to) {
		return time.Time{}, time.Time{}, nil, service.ErrValidationDate
	}

	return from, to, req.Type, nil
}
