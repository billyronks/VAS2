package metrics

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"vas/smsc/internal/config"
	"vas/smsc/internal/logging"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

type Server struct {
	cfg    config.MetricsConfig
	logger *logging.Logger
	srv    *http.Server
	once   sync.Once

	mu                sync.RWMutex
	MessagesAccepted  uint64
	MessagesRejected  uint64
	processingSamples []time.Duration
}

func NewServer(cfg config.MetricsConfig, logger *logging.Logger) *Server {
	server := &Server{cfg: cfg, logger: logger}
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", server.handleMetrics)
	server.srv = &http.Server{Addr: cfg.ListenAddress, Handler: mux}
	return server
}

func (s *Server) Start(ctx context.Context) error {
	var onceErr error
	s.once.Do(func() {
		go func() {
			<-ctx.Done()
			_ = s.srv.Shutdown(context.Background())
		}()

		go func() {
			if err := s.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				onceErr = err
			}
		}()
	})
	return onceErr
}

func (s *Server) Stop() {
	_ = s.srv.Shutdown(context.Background())
}

func (s *Server) ObserveLatency(d time.Duration) {
	s.mu.Lock()
	s.processingSamples = append(s.processingSamples, d)
	if len(s.processingSamples) > 1000 {
		s.processingSamples = s.processingSamples[len(s.processingSamples)-1000:]
	}
	s.mu.Unlock()
}

func (s *Server) IncAccepted() {
	s.mu.Lock()
	s.MessagesAccepted++
	s.mu.Unlock()
}

func (s *Server) IncRejected() {
	s.mu.Lock()
	s.MessagesRejected++
	s.mu.Unlock()
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	avg := time.Duration(0)
	if len(s.processingSamples) > 0 {
		var sum time.Duration
		for _, sample := range s.processingSamples {
			sum += sample
		}
		avg = sum / time.Duration(len(s.processingSamples))
	}

	_, _ = fmt.Fprintf(w, "smsc_messages_accepted_total %d\n", s.MessagesAccepted)
	_, _ = fmt.Fprintf(w, "smsc_messages_rejected_total %d\n", s.MessagesRejected)
	_, _ = fmt.Fprintf(w, "smsc_processing_latency_avg_seconds %.6f\n", avg.Seconds())
}

func GenerateID() string {
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), rand.Int63())
}
