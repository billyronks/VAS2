package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"vas/smsc/internal/config"
	"vas/smsc/internal/logging"
	"vas/smsc/internal/metrics"
	"vas/smsc/internal/model"
	"vas/smsc/internal/pipeline"
	"vas/smsc/internal/storage"
)

type Server struct {
	cfg    config.HTTPConfig
	logger *logging.Logger
	stores *storage.Stores
	pipe   *pipeline.Engine
	srv    *http.Server
}

type inboundRequest struct {
	TenantID    string            `json:"tenant_id"`
	Source      string            `json:"source"`
	Destination string            `json:"destination"`
	Payload     string            `json:"payload"`
	Metadata    map[string]string `json:"metadata"`
}

type response struct {
	ID      string `json:"id"`
	Message string `json:"message"`
}

func NewServer(cfg config.HTTPConfig, logger *logging.Logger, stores *storage.Stores, pipe *pipeline.Engine) *Server {
	srv := &Server{cfg: cfg, logger: logger, stores: stores, pipe: pipe}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/messages", srv.handleMessage)
	srv.srv = &http.Server{Addr: cfg.ListenAddress, Handler: mux}
	return srv
}

func (s *Server) Run(ctx context.Context) error {
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.srv.Shutdown(shutdownCtx)
	}()

	if err := s.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (s *Server) Shutdown(ctx context.Context) {
	_ = s.srv.Shutdown(ctx)
}

func (s *Server) handleMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req inboundRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}

	msg := model.Message{
		ID:          metrics.GenerateID(),
		TenantID:    req.TenantID,
		Source:      req.Source,
		Destination: req.Destination,
		Payload:     req.Payload,
		Protocol:    "HTTP",
		ReceivedAt:  time.Now().UTC(),
		Metadata:    req.Metadata,
	}

	s.pipe.Submit(msg)
	s.logger.Info("http message accepted", msg.ID)

	resp := response{ID: msg.ID, Message: "accepted"}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
