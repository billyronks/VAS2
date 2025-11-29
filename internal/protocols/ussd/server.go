package ussd

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/vas/smsc/internal/messaging"
	"github.com/vas/smsc/internal/sce"
	"github.com/vas/smsc/internal/storage"
)

// Server handles USSD requests from MNO gateways.
type Server struct {
	addr   string
	flows  *sce.Engine
	broker *messaging.Broker
	store  storage.Repository
}

// New constructs a USSD server.
func New(addr string, flows *sce.Engine, broker *messaging.Broker, store storage.Repository) *Server {
	return &Server{addr: addr, flows: flows, broker: broker, store: store}
}

// Start binds the HTTP server.
func (s *Server) Start(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/ussd", s.handleSession)

	srv := &http.Server{Addr: s.addr, Handler: mux}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Printf("ussd gateway listening on %s", s.addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		FlowID   string `json:"flow_id"`
		Session  string `json:"session"`
		MSISDN   string `json:"msisdn"`
		Input    string `json:"input"`
		TenantID string `json:"tenant_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}

	msg := messaging.Message{
		ID:        payload.Session,
		TenantID:  payload.TenantID,
		From:      payload.MSISDN,
		To:        payload.FlowID,
		Text:      payload.Input,
		Protocol:  "USSD",
		Direction: messaging.DirectionMO,
		Status:    messaging.StatusQueued,
		Metadata:  map[string]string{"session": payload.Session},
		CreatedAt: time.Now(),
	}

	if err := s.store.StoreMessage(r.Context(), msg); err != nil {
		log.Printf("ussd store error: %v", err)
	}

	nextMsg, err := s.flows.Execute(r.Context(), payload.FlowID, msg, payload.Input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := s.broker.Enqueue(r.Context(), nextMsg); err != nil {
		http.Error(w, err.Error(), http.StatusTooManyRequests)
		return
	}

	_ = json.NewEncoder(w).Encode(map[string]string{
		"text": nextMsg.Text,
	})
}
