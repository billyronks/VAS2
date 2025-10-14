package smpp

import (
	"context"
	"time"

	"vas/smsc/internal/config"
	"vas/smsc/internal/logging"
	"vas/smsc/internal/model"
	"vas/smsc/internal/pipeline"
)

type Server struct {
	cfg    config.SMPPConfig
	logger *logging.Logger
	pipe   *pipeline.Engine

	stop chan struct{}
}

func NewServer(cfg config.SMPPConfig, logger *logging.Logger, pipe *pipeline.Engine) *Server {
	return &Server{cfg: cfg, logger: logger, pipe: pipe, stop: make(chan struct{})}
}

func (s *Server) Run(ctx context.Context) error {
	ticker := time.NewTicker(s.cfg.EnquireLinkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-s.stop:
			return nil
		case <-ticker.C:
			s.logger.Debug("SMPP enquire link tick")
		}
	}
}

func (s *Server) Stop() {
	close(s.stop)
}

func (s *Server) SubmitFromSMPP(msg model.Message) {
	msg.Protocol = "SMPP"
	msg.ReceivedAt = time.Now().UTC()
	s.pipe.Submit(msg)
	s.logger.Info("smpp message accepted", msg.ID)
}
