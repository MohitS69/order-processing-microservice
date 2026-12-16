package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"auth-service/internal/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	if err := app.New().Run(ctx); err != nil {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
}
