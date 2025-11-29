package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/vas/smsc/internal/firewall"
	"github.com/vas/smsc/internal/messaging"
	"github.com/vas/smsc/internal/storage"
	"github.com/vas/smsc/internal/tenant"
)

// Server exposes HTTP/HTTPS interfaces for partners and dashboards.
type Server struct {
	addr     string
	broker   *messaging.Broker
	store    storage.Repository
	tenants  *tenant.Manager
	firewall *firewall.Engine
	started  atomic.Bool
	server   *http.Server
	metrics  *Metrics
}

// Metrics provides simple counters for API usage.
type Metrics struct {
	Submitted atomic.Int64
	Rejected  atomic.Int64
}

// New constructs a new Server.
func New(addr string, broker *messaging.Broker, store storage.Repository, tenants *tenant.Manager, fw *firewall.Engine) *Server {
	return &Server{addr: addr, broker: broker, store: store, tenants: tenants, firewall: fw, metrics: &Metrics{}}
}

// Start begins listening for HTTP requests.
func (s *Server) Start(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/messages", s.handleSubmit)
	mux.HandleFunc("/api/v1/tenants", s.handleTenants)
	mux.HandleFunc("/api/v1/services", s.handleServices)
	mux.HandleFunc("/api/v1/metrics", s.handleMetrics)

	s.server = &http.Server{Addr: s.addr, Handler: mux}
	s.started.Store(true)

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.server.Shutdown(shutdownCtx)
	}()

	log.Printf("http api listening on %s", s.addr)
	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (s *Server) handleSubmit(w http.ResponseWriter, r *http.Request) {
	if !s.started.Load() {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	tenantID := r.Header.Get("X-Tenant-ID")
	if tenantID == "" {
		http.Error(w, "missing tenant header", http.StatusBadRequest)
		return
	}

	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if action := s.firewall.EvaluateIP(host); action == firewall.ActionBlock {
		s.metrics.Rejected.Add(1)
		http.Error(w, "blocked", http.StatusForbidden)
		return
	}

	var payload struct {
		To       string `json:"to"`
		From     string `json:"from"`
		Text     string `json:"text"`
		Protocol string `json:"protocol"`
		Priority int    `json:"priority"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}

	msg := messaging.Message{
		ID:        fmt.Sprintf("http-%d", time.Now().UnixNano()),
		TenantID:  tenantID,
		From:      payload.From,
		To:        payload.To,
		Text:      payload.Text,
		Protocol:  "HTTP",
		Direction: messaging.DirectionMT,
		Status:    messaging.StatusQueued,
		Priority:  payload.Priority,
		Metadata:  map[string]string{"protocol_requested": payload.Protocol},
		CreatedAt: time.Now(),
	}

	decision := s.firewall.Evaluate(r.Context(), msg)
	if decision.Action == firewall.ActionBlock {
		s.metrics.Rejected.Add(1)
		http.Error(w, "message blocked", http.StatusForbidden)
		return
	}

	if err := s.broker.Enqueue(r.Context(), msg); err != nil {
		s.metrics.Rejected.Add(1)
		http.Error(w, "queue full", http.StatusTooManyRequests)
		return
	}

	s.metrics.Submitted.Add(1)
	_ = s.store.StoreMessage(r.Context(), msg)
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(map[string]string{"id": msg.ID})
}

func (s *Server) handleTenants(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		tenants := s.tenants.List(r.Context())
		_ = json.NewEncoder(w).Encode(tenants)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleServices(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		tenantID := r.URL.Query().Get("tenant_id")
		if tenantID == "" {
			http.Error(w, "tenant_id required", http.StatusBadRequest)
			return
		}
		services, err := s.store.ListServices(r.Context(), tenantID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(services)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	_ = json.NewEncoder(w).Encode(map[string]int64{
		"submitted": s.metrics.Submitted.Load(),
		"rejected":  s.metrics.Rejected.Load(),
	})
}
