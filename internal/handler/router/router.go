package router

import (
	"net/http"
	"salesTracker/internal/handler"

	"github.com/wb-go/wbf/ginext"
)

func New(h *handler.Handler) *ginext.Engine {
	e := ginext.New("")
	e.Use(ginext.Recovery(), ginext.Logger())

	api := e.Group("/api")
	{
		analytics := api.Group("/analytics")
		{
			analytics.GET("/summary", h.GetAnalyticsSummary)
			analytics.GET("/daily", h.GetAnalyticsDaily)
			analytics.GET("/monthly", h.GetAnalyticsMonthly)
			analytics.GET("/categories", h.GetAnalyticsByCategory)
		}

		transactions := api.Group("/transactions")
		{
			transactions.POST("", h.CreateTransaction)
			transactions.GET("", h.GetTransactions)
			transactions.GET("/:id", h.GetTransactionByID)
			transactions.GET("/csv", h.ExportTransactionsCSV)
			transactions.PUT("/:id", h.UpdateTransaction)
			transactions.PATCH("/:id", h.PatchTransaction)
			transactions.DELETE("/:id", h.DeleteTransaction)
		}

	}

	e.NoRoute(func(c *ginext.Context) {
		switch c.Request.URL.Path {
		case "/":
			http.ServeFile(c.Writer, c.Request, "./static/index.html")
		default:
			c.Status(http.StatusNotFound)
		}
	})

	return e
}
