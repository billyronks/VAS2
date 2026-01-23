package observability

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// MetricsServer exposes Prometheus metrics endpoint.
type MetricsServer struct {
	handler   http.Handler
	registry  *prometheus.Registry
	reqCount  *prometheus.CounterVec
	reqDur    *prometheus.HistogramVec
}

func NewMetricsServer() *MetricsServer {
	registry := prometheus.NewRegistry()
	
	// Register default Go/Process collectors
	registry.MustRegister(collectors.NewGoCollector())
	registry.MustRegister(collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))

	// Define Custom Metrics
	reqCount := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests processed",
		},
		[]string{"method", "status", "path"},
	)
	
	reqDur := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "status", "path"},
	)

	registry.MustRegister(reqCount)
	registry.MustRegister(reqDur)

	return &MetricsServer{
		handler:  promhttp.HandlerFor(registry, promhttp.HandlerOpts{}),
		registry: registry,
		reqCount: reqCount,
		reqDur:   reqDur,
	}
}

func (m *MetricsServer) Handler() http.Handler { return m.handler }

// Middleware wraps an HTTP handler to track request metrics
func (m *MetricsServer) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		// Wrap ResponseWriter to capture status code
		rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		
		next.ServeHTTP(rw, r)
		
		duration := time.Since(start).Seconds()
		status := strconv.Itoa(rw.status)
		
		// Use simple path to avoid high cardinality (optional: sanitize path)
		path := r.URL.Path
		
		m.reqCount.WithLabelValues(r.Method, status, path).Inc()
		m.reqDur.WithLabelValues(r.Method, status, path).Observe(duration)
	})
}

func (m *MetricsServer) Serve(ctx context.Context, addr string) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           m.handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	return srv.ListenAndServe()
}

// responseWriter wrapper to capture status code
type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}
