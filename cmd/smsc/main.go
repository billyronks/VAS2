package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"vas/smsc/internal/app"
	"vas/smsc/internal/logging"
)

func main() {
	logger := logging.MustNewLogger()
	defer logger.Sync()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	application, err := app.New(logger)
	if err != nil {
		logger.Fatal("failed to create application", err)
	}

	if err := application.Start(ctx); err != nil {
		logger.Fatal("application terminated", err)
	}

	<-ctx.Done()
	application.Stop()
	os.Exit(0)
}
