package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"auth-service/config"
	"auth-service/internal/infra/di"
	"auth-service/internal/presentation"

	"github.com/samber/do/v2"
)

type App struct {
	Injector *do.RootScope
	Router   *http.ServeMux
	Server   *http.Server
	Config   *config.Config
}

func New() *App {
	return Setup(di.SetupDI())
}

func Setup(injector *do.RootScope) *App {
	cfg := do.MustInvoke[*config.Config](injector)
	handler := do.MustInvoke[*presentation.HTTPHandler](injector)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler: mux,
	}

	return &App{
		Injector: injector,
		Router:   mux,
		Server:   server,
		Config:   cfg,
	}
}

func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		fmt.Printf("server is running on port %d\n", a.Config.HTTPPort)
		if err := a.Server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		a.Injector.Shutdown()
		return err
	case <-ctx.Done():
	}

	fmt.Println("Shutting down server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	shutdownErr := a.Server.Shutdown(shutdownCtx)
	if shutdownErr != nil {
		fmt.Println("Shutdown with an error", shutdownErr)
	}
	a.Injector.Shutdown()
	fmt.Println("Shutdown complete")
	return shutdownErr
}
