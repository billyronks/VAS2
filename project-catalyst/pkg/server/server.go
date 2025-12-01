package server

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

// HTTPServer wraps http.Server with graceful shutdown.
type HTTPServer struct {
	Server *http.Server
}

// Config holds HTTP server configuration
type Config struct {
	ReadHeaderTimeout time.Duration
	TLSConfig         *tls.Config
}

func NewHTTPServer(handler http.Handler, addr string, cfg *Config) *HTTPServer {
	srv := &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	if cfg != nil {
		if cfg.ReadHeaderTimeout > 0 {
			srv.ReadHeaderTimeout = cfg.ReadHeaderTimeout
		}
		if cfg.TLSConfig != nil {
			srv.TLSConfig = cfg.TLSConfig
		}
	}

	return &HTTPServer{Server: srv}
}

func (s *HTTPServer) Start(ctx context.Context, logger *slog.Logger) error {
	ln, err := net.Listen("tcp", s.Server.Addr)
	if err != nil {
		return err
	}
	go func() {
		<-ctx.Done()
		ctxShutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := s.Server.Shutdown(ctxShutdown); err != nil {
			logger.Error("http server shutdown failed", "error", err)
		}
	}()
	logger.Info("http server listening", "addr", s.Server.Addr)
	if s.Server.TLSConfig != nil {
		return s.Server.ServeTLS(ln, "", "")
	}

	return s.Server.Serve(ln)
}

// GRPCServer handles gRPC endpoints with optional TLS.
type GRPCServer struct {
	Server *grpc.Server
	Addr   string
}

// NewGRPCServer creates a new gRPC server with optional TLS.
func NewGRPCServer(addr string, tlsConfig *tls.Config, opts ...grpc.ServerOption) (*GRPCServer, error) {
	if tlsConfig != nil {
		opts = append(opts, grpc.Creds(credentials.NewTLS(tlsConfig)))
	}
	s := grpc.NewServer(opts...)

	return &GRPCServer{Server: s, Addr: addr}, nil
}

// Start begins listening on the configured address.
func (s *GRPCServer) Start(ctx context.Context, logger *slog.Logger) error {
	ln, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return fmt.Errorf("grpc listen: %w", err)
	}
	go func() {
		<-ctx.Done()

		stopped := make(chan struct{})
		go func() {
			s.Server.GracefulStop()
			close(stopped)
		}()

		select {
		case <-stopped:
		case <-time.After(5 * time.Second):
			s.Server.Stop()
		}
	}()
	logger.Info("grpc server listening", "addr", s.Addr)

	return s.Server.Serve(ln)
}
