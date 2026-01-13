package analytic

import "time"

type GetAnalyticsRequest struct {
	From time.Time `form:"from" time_format:"2006-01-02" binding:"required"`
	To   time.Time `form:"to"   time_format:"2006-01-02" binding:"required"`
	Type *string   `form:"type" binding:"omitempty,oneof=income expense"`
}

type SummaryResponse struct {
	Sum          string `json:"sum"`
	Avg          string `json:"avg"`
	Count        int    `json:"count"`
	Median       string `json:"median"`
	Percentile90 string `json:"percentile_90"`
}

type DailyStatResponse struct {
	Date  string `json:"date"`
	Sum   string `json:"sum"`
	Avg   string `json:"avg"`
	Count int    `json:"count"`
}

type MonthlyStatResponse struct {
	Month string `json:"month"`
	Sum   string `json:"sum"`
	Avg   string `json:"avg"`
	Count int    `json:"count"`
}

type CategoryStatResponse struct {
	Category string `json:"category"`
	Sum      string `json:"sum"`
	Avg      string `json:"avg"`
	Count    int    `json:"count"`
}
