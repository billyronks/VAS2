package main

import (
	"context"
	"flag"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/vas/smsc/internal/app"
	"github.com/vas/smsc/internal/config"
	"github.com/vas/smsc/internal/storage"
)

func main() {
	cfgPath := flag.String("config", "config.json", "Path to configuration file")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	repo := storage.NewMemoryStore()
	application := app.New(cfg, repo)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if err := application.Start(ctx); err != nil {
		log.Fatalf("application start failed: %v", err)
	}

	log.Printf("SMSC %s running (env=%s, maxTPS=%d)", cfg.Name, cfg.Environment, cfg.MaxSystemTPS)

	<-ctx.Done()
	log.Println("shutting down...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	go func() {
		<-shutdownCtx.Done()
		application.Wait()
	}()
	application.Wait()
	log.Println("shutdown complete")
}
