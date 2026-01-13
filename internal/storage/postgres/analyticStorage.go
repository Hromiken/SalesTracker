package postgres

import (
	"context"
	"database/sql"
	"salesTracker/internal/storage/entity"
	"time"
)

type AnalyticStorage struct {
	db *sql.DB
}

func NewAnalyticStorage(db *sql.DB) *AnalyticStorage {
	return &AnalyticStorage{db: db}
}

// GetSummary — суммарная аналитика.
func (a *AnalyticStorage) GetSummary(
	ctx context.Context,
	from, to time.Time,
	txType *string,
) (*entity.Analytics, error) {

	query := `
SELECT
    COALESCE(SUM(amount), 0),
    COALESCE(AVG(amount), 0),
    COUNT(amount),
    COALESCE(PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY amount), 0),
    COALESCE(PERCENTILE_CONT(0.9) WITHIN GROUP (ORDER BY amount), 0)
FROM wb.transactions
WHERE date >= $1::date AND date <= $2::date
  AND ($3::varchar IS NULL OR type = $3::varchar);
`

	var res entity.Analytics
	err := a.db.QueryRowContext(ctx, query, from, to, txType).Scan(
		&res.Sum,
		&res.Avg,
		&res.Count,
		&res.Median,
		&res.Percentile90,
	)
	if err != nil {
		return nil, err
	}

	return &res, nil
}

// GetDailyStats — статистика по дням.
func (a *AnalyticStorage) GetDailyStats(
	ctx context.Context,
	from, to time.Time,
	txType *string,
) ([]entity.DailyStat, error) {

	query := `
SELECT
    date,
    SUM(amount),
    AVG(amount),
    COUNT(amount)
FROM wb.transactions
WHERE date >= $1::date AND date <= $2::date
  AND ($3 IS NULL OR type = $3)
GROUP BY date
ORDER BY date;
`

	rows, err := a.db.QueryContext(ctx, query, from, to, txType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := make([]entity.DailyStat, 0)
	for rows.Next() {
		var d entity.DailyStat
		err = rows.Scan(&d.Date, &d.Sum, &d.Avg, &d.Count)
		if err != nil {
			return nil, err
		}
		stats = append(stats, d)
	}

	return stats, nil
}

// GetMonthlyStats — статистика по месяцам.
func (a *AnalyticStorage) GetMonthlyStats(
	ctx context.Context,
	from, to time.Time,
	txType *string,
) ([]entity.MonthlyStat, error) {

	query := `
SELECT
    DATE_TRUNC('month', date) AS month,
    SUM(amount),
    AVG(amount),
    COUNT(amount)
FROM wb.transactions
WHERE date >= $1::date AND date <= $2::date
  AND ($3 IS NULL OR type = $3)
GROUP BY month
ORDER BY month;
`

	rows, err := a.db.QueryContext(ctx, query, from, to, txType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]entity.MonthlyStat, 0)
	for rows.Next() {
		var m entity.MonthlyStat
		err = rows.Scan(&m.Month, &m.Sum, &m.Avg, &m.Count)
		if err != nil {
			return nil, err
		}
		result = append(result, m)
	}

	return result, nil
}

// GetCategoryStats — статистика по категориям.
func (a *AnalyticStorage) GetCategoryStats(
	ctx context.Context,
	from, to time.Time,
	txType *string,
) ([]entity.CategoryStat, error) {

	query := `
SELECT
    category,
    SUM(amount),
    AVG(amount),
    COUNT(amount)
FROM wb.transactions
WHERE date >= $1::date AND date <= $2::date
  AND ($3 IS NULL OR type = $3)
GROUP BY category
ORDER BY SUM(amount) DESC;
`

	rows, err := a.db.QueryContext(ctx, query, from, to, txType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]entity.CategoryStat, 0)
	for rows.Next() {
		var c entity.CategoryStat
		err = rows.Scan(&c.Category, &c.Sum, &c.Avg, &c.Count)
		if err != nil {
			return nil, err
		}
		result = append(result, c)
	}

	return result, nil
}
