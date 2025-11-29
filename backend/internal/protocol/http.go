package protocol

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/example/smsc/internal/core"
)

// HTTPConnector accepts HTTP/HTTPS MO traffic.
type HTTPConnector struct {
	name     string
	server   *http.Server
	queue    chan<- *core.Message
	inFlight int64
}

// NewHTTPConnector creates a connector.
func NewHTTPConnector(name, addr string) *HTTPConnector {
	return &HTTPConnector{name: name, server: &http.Server{Addr: addr}}
}

func (h *HTTPConnector) Name() string { return h.name }

// Start boots the HTTP server.
func (h *HTTPConnector) Start(ctx context.Context, queue chan<- *core.Message) error {
	h.queue = queue
	mux := http.NewServeMux()
	mux.HandleFunc("/mo", h.handleMO)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	h.server.Handler = mux

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = h.server.Shutdown(shutdownCtx)
	}()

	log.Printf("http connector %s listening on %s", h.name, h.server.Addr)
	if err := h.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (h *HTTPConnector) handleMO(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		ID          string            `json:"id"`
		TenantID    string            `json:"tenant_id"`
		Source      string            `json:"source"`
		Destination string            `json:"destination"`
		Text        string            `json:"text"`
		Channel     string            `json:"channel"`
		Metadata    map[string]string `json:"metadata"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	protocol := core.ProtocolHTTP
	if payload.Channel != "" {
		if parsed, ok := core.ParseProtocol(payload.Channel); ok {
			protocol = parsed
		} else {
			if payload.Metadata == nil {
				payload.Metadata = make(map[string]string)
			}
			payload.Metadata["declared_channel"] = strings.ToUpper(payload.Channel)
		}
	}
	msg := &core.Message{
		ID:          payload.ID,
		TenantID:    payload.TenantID,
		Protocol:    protocol,
		Source:      payload.Source,
		Destination: payload.Destination,
		Payload:     []byte(payload.Text),
		SubmitTime:  time.Now(),
		Metadata:    payload.Metadata,
	}
	select {
	case h.queue <- msg:
		atomic.AddInt64(&h.inFlight, 1)
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("accepted"))
	default:
		http.Error(w, "queue full", http.StatusServiceUnavailable)
	}
}

// Stop stops the server.
func (h *HTTPConnector) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return h.server.Shutdown(ctx)
}

// Metrics returns queue counters.
func (h *HTTPConnector) Metrics() map[string]interface{} {
	return map[string]interface{}{"in_flight": atomic.LoadInt64(&h.inFlight)}
}
