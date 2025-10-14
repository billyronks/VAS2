package ussd

import (
	"context"
	"time"

	"vas/smsc/internal/config"
	"vas/smsc/internal/logging"
	"vas/smsc/internal/model"
	"vas/smsc/internal/pipeline"
	"vas/smsc/internal/storage"
)

type Gateway struct {
	cfg    config.USSDConfig
	logger *logging.Logger
	stores *storage.Stores
	pipe   *pipeline.Engine

	stop chan struct{}
}

func NewGateway(cfg config.USSDConfig, logger *logging.Logger, stores *storage.Stores, pipe *pipeline.Engine) *Gateway {
	return &Gateway{cfg: cfg, logger: logger, stores: stores, pipe: pipe, stop: make(chan struct{})}
}

func (g *Gateway) Run(ctx context.Context) error {
	ticker := time.NewTicker(time.Second * 10)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-g.stop:
			return nil
		case <-ticker.C:
			g.logger.Debug("USSD session sweep")
		}
	}
}

func (g *Gateway) Stop() {
	close(g.stop)
}

func (g *Gateway) SubmitFromUSSD(msg model.Message) {
	msg.Protocol = "USSD"
	msg.ReceivedAt = time.Now().UTC()
	g.pipe.Submit(msg)
	g.logger.Info("ussd message accepted", msg.ID)
}
