package sigtran

import (
	"context"
	"time"

	"vas/smsc/internal/config"
	"vas/smsc/internal/logging"
	"vas/smsc/internal/model"
	"vas/smsc/internal/pipeline"
)

type Server struct {
	cfg    config.SIGTRANConfig
	logger *logging.Logger
	pipe   *pipeline.Engine

	stop chan struct{}
}

func NewServer(cfg config.SIGTRANConfig, logger *logging.Logger, pipe *pipeline.Engine) *Server {
	return &Server{cfg: cfg, logger: logger, pipe: pipe, stop: make(chan struct{})}
}

func (s *Server) Run(ctx context.Context) error {
	ticker := time.NewTicker(time.Second * 15)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-s.stop:
			return nil
		case <-ticker.C:
			s.logger.Debug("SIGTRAN heartbeat", s.cfg.RoutingContexts)
		}
	}
}

func (s *Server) Stop() {
	close(s.stop)
}

func (s *Server) Submit(msg model.Message) {
	msg.Protocol = "SIGTRAN"
	msg.ReceivedAt = time.Now().UTC()
	s.pipe.Submit(msg)
	s.logger.Info("sigtran message accepted", msg.ID)
}
