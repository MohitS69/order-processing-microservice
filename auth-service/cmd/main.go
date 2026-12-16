package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"auth-service/internal/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	if err := app.New().Run(ctx); err != nil {
		fmt.Println("server error:", err)
		os.Exit(1)
	}
}
