package observability

import (
	"context"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// MetricsServer exposes Prometheus metrics endpoint.
type MetricsServer struct {
	handler http.Handler
}

func NewMetricsServer() *MetricsServer {
	registry := prometheus.NewRegistry()
	return &MetricsServer{handler: promhttp.HandlerFor(registry, promhttp.HandlerOpts{})}
}

func (m *MetricsServer) Handler() http.Handler { return m.handler }

func (m *MetricsServer) Serve(ctx context.Context, addr string) error {
	srv := &http.Server{
		Addr:    addr,
		Handler: m.handler,
	}
	go func() {
		<-ctx.Done()
		srv.Close()
	}()
	return srv.ListenAndServe()
}
