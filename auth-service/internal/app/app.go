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
	"shared/telemetry"

	"github.com/samber/do/v2"
)

type App struct {
	Injector  *do.RootScope
	Router    *http.ServeMux
	Server    *http.Server
	Config    *config.Config
	Telemetry *telemetry.Telemetry
}

func New() *App {
	return Setup(di.SetupDI())
}

func Setup(injector *do.RootScope) *App {
	cfg := do.MustInvoke[*config.Config](injector)

	tel, err := telemetry.Setup(context.Background(), telemetry.Config{
		ServiceName:    cfg.SerivceName,
		ServiceVersion: cfg.Version,
		Environment:    cfg.ENV,
		OTLPEndpoint:   cfg.OTel.ExporterOTLPEndpoint,
		OTLPInsecure:   cfg.OTel.ExporterOTLPInsecure,
		Stdout:         cfg.ENV == "development",
	})
	if err != nil {
		panic(fmt.Sprintf("failed to setup telemetry: %v", err))
	}

	handler := do.MustInvoke[*presentation.HTTPHandler](injector)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler: mux,
	}

	return &App{
		Injector:  injector,
		Router:    mux,
		Server:    server,
		Config:    cfg,
		Telemetry: tel,
	}
}

func (a *App) Run(ctx context.Context) error {
	logger := a.Telemetry.Logger

	errCh := make(chan error, 1)
	go func() {
		logger.Info("server is running", "port", a.Config.HTTPPort)
		if err := a.Server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		a.Injector.Shutdown()
		_ = a.Telemetry.Shutdown(context.Background())
		return err
	case <-ctx.Done():
	}

	logger.Info("Shutting down server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	shutdownErr := a.Server.Shutdown(shutdownCtx)
	if shutdownErr != nil {
		logger.Error("Shutdown with an error", "error", shutdownErr)
	}
	a.Injector.Shutdown()
	if err := a.Telemetry.Shutdown(context.Background()); err != nil {
		logger.Error("failed to shutdown telemetry", "error", err)
	}
	logger.Info("Shutdown complete")
	return shutdownErr
}
