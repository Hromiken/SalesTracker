package app

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"salesTracker/config"
	"salesTracker/internal/handler"
	"salesTracker/internal/handler/router"
	analyticService "salesTracker/internal/service/analytic-service"
	transactionService "salesTracker/internal/service/transaction-service"
	"salesTracker/internal/storage/postgres"
	"syscall"
	"time"

	"github.com/wb-go/wbf/zlog"
)

func Run() {
	cfg, err := config.NewAppConfig()
	if err != nil {
		panic(err)
	}

	zlog.Init()
	err = zlog.SetLevel(cfg.Logger.LogLevel)
	if err != nil {
		panic(err)
	}
	zlog.Logger.Info().Msg("Logger initialized")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	p, err := postgres.NewPostgresStorage(cfg.Database)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("Failed to connect to database")
		panic(err)
	}
	zlog.Logger.Info().Msg("Postgres initialized")

	transactionStorage := postgres.NewTransactionRepo(p)
	analyticStorage := postgres.NewAnalyticStorage(p)

	txService := transactionService.NewTransactionService(transactionStorage)
	anlService := analyticService.NewAnalyticService(analyticStorage)

	h := handler.NewHandler(txService, anlService)
	rou := router.New(h)
	server := &http.Server{
		Addr:    cfg.Server.Addr,
		Handler: rou,
	}

	go func() {
		zlog.Logger.Info().Msg("server started on " + cfg.Server.Addr)
		err = server.ListenAndServe()
		if err != nil && !errors.Is(http.ErrServerClosed, err) {
			zlog.Logger.Fatal().Err(err).Msg("server failed")
		}
	}()

	<-ctx.Done()
	zlog.Logger.Info().Msg("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = server.Shutdown(shutdownCtx)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("graceful shutdown failed")
	}

	zlog.Logger.Info().Msg("server stopped gracefully")
}
