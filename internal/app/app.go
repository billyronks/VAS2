package app

import (
	"context"
	"fmt"
	"sync"
	"time"

	"vas/smsc/internal/config"
	"vas/smsc/internal/firewall"
	"vas/smsc/internal/logging"
	"vas/smsc/internal/metrics"
	"vas/smsc/internal/pipeline"
	"vas/smsc/internal/protocols/httpapi"
	"vas/smsc/internal/protocols/sigtran"
	"vas/smsc/internal/protocols/smpp"
	"vas/smsc/internal/protocols/ussd"
	"vas/smsc/internal/storage"
)

type Application struct {
	logger   *logging.Logger
	cfg      *config.Config
	metrics  *metrics.Server
	stores   *storage.Stores
	pipeline *pipeline.Engine

	httpAPI *httpapi.Server
	smpp    *smpp.Server
	sigtran *sigtran.Server
	ussd    *ussd.Gateway

	firewall *firewall.Engine

	shutdown sync.Once
}

func New(logger *logging.Logger) (*Application, error) {
	cfg := config.Load()
	metricsSrv := metrics.NewServer(cfg.Metrics, logger)

	stores, err := storage.NewStores(cfg.Storage, logger)
	if err != nil {
		return nil, fmt.Errorf("init stores: %w", err)
	}

	policy := firewall.NewEngine(cfg.Firewall, logger, stores)

	pipe := pipeline.NewEngine(cfg.Pipeline, logger, metricsSrv, stores, policy)

	httpSrv := httpapi.NewServer(cfg.HTTP, logger, stores, pipe)
	smppSrv := smpp.NewServer(cfg.SMPP, logger, pipe)
	sigtranSrv := sigtran.NewServer(cfg.SIGTRAN, logger, pipe)
	ussdGw := ussd.NewGateway(cfg.USSD, logger, stores, pipe)

	return &Application{
		logger:   logger,
		cfg:      cfg,
		metrics:  metricsSrv,
		stores:   stores,
		pipeline: pipe,
		httpAPI:  httpSrv,
		smpp:     smppSrv,
		sigtran:  sigtranSrv,
		ussd:     ussdGw,
		firewall: policy,
	}, nil
}

func (a *Application) Start(ctx context.Context) error {
	if err := a.metrics.Start(ctx); err != nil {
		return fmt.Errorf("start metrics: %w", err)
	}

	a.pipeline.Start()

	runGroup := []struct {
		name string
		run  func(context.Context) error
	}{
		{"http", a.httpAPI.Run},
		{"smpp", a.smpp.Run},
		{"sigtran", a.sigtran.Run},
		{"ussd", a.ussd.Run},
	}

	for _, svc := range runGroup {
		svc := svc
		go func() {
			if err := svc.run(ctx); err != nil {
				a.logger.Error("service stopped", svc.name, err)
			}
		}()
	}

	a.logger.Info("smsc platform started")
	return nil
}

func (a *Application) Stop() {
	a.shutdown.Do(func() {
		stopCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		a.logger.Info("shutting down smsc components")
		a.httpAPI.Shutdown(stopCtx)
		a.smpp.Stop()
		a.sigtran.Stop()
		a.ussd.Stop()
		a.pipeline.Stop()
		a.metrics.Stop()
		a.stores.Close()
	})
}
