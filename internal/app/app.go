package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/badmonkeyemail/telemetry/internal/ccsds"
	"github.com/badmonkeyemail/telemetry/internal/config"
	"github.com/badmonkeyemail/telemetry/internal/ingress"
	"github.com/badmonkeyemail/telemetry/internal/model"
	"github.com/badmonkeyemail/telemetry/internal/observability"
	"github.com/badmonkeyemail/telemetry/internal/pipeline"
)

type App struct {
	cfg     config.Config
	logger  *slog.Logger
	metrics *ingress.Metrics
}

func New(cfg config.Config, logger *slog.Logger) (*App, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &App{cfg: cfg, logger: logger, metrics: &ingress.Metrics{}}, nil
}

func (a *App) Run(parent context.Context) error {
	queue := make(chan model.RawFrame, a.cfg.Server.IngressQueueSize)
	worker := pipeline.NewWorker(queue, ccsds.StubProcessor{}, a.logger)

	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		worker.Run(ctx)
	}()

	for _, stationCfg := range a.cfg.Stations {
		stationCfg := stationCfg
		server := ingress.NewUDPServer(stationCfg, queue, a.metrics, a.logger)
		wg.Add(1)
		go func(cfg config.StationConfig) {
			defer wg.Done()
			if err := server.ListenAndServe(ctx); err != nil && !errors.Is(err, context.Canceled) {
				a.logger.Error("station listener stopped", "station", cfg.ID, "error", err)
				cancel()
			}
		}(stationCfg)
	}

	httpServer := &http.Server{
		Addr:              a.cfg.Server.HTTPListen,
		Handler:           observability.NewHandler(a.metrics),
		ReadHeaderTimeout: 5 * time.Second,
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		a.logger.Info("observability HTTP server started", "listen", a.cfg.Server.HTTPListen)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			a.logger.Error("observability server failed", "error", err)
			cancel()
		}
	}()

	<-ctx.Done()
	timeout, _ := time.ParseDuration(a.cfg.Server.ShutdownTimeout)
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), timeout)
	defer shutdownCancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		a.logger.Warn("HTTP shutdown failed", "error", err)
	}
	wg.Wait()
	return nil
}

var _ = fmt.Sprintf
