package main

import (
	"auth-service/config"
	"auth-service/internal/infra/di"
	"auth-service/internal/presentation"
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/samber/do/v2"
)

func main() {
	inj := di.SetupDI()
	mux := http.NewServeMux()
	http_handler := do.MustInvoke[*presentation.HTTPHandler](inj)
	config := do.MustInvoke[*config.Config](inj)
	http_handler.RegisterRoutes(mux)
	srv := http.Server{
		Handler: mux,
		Addr:    fmt.Sprintf(":%d", config.HTTPPort),
	}
	go func() {
		fmt.Printf("server is running on port %d\n", config.HTTPPort)
		srv.ListenAndServe()
	}()
	shutdown, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	<-shutdown.Done()

	fmt.Println("Shutting down server")
	// giving 5 seconds to the server to shutdown.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		fmt.Println("Shutdown with an error", err)
	}
	inj.Shutdown()
	fmt.Println("Shutdown complete")
}
