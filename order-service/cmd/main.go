package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"shared/telemetry"
	"time"

	"order-service/internal/orders"
	"order-service/internal/orders/features/place_order"
	"order-service/pkg/app"
	authpkg "order-service/pkg/auth"
	"order-service/pkg/config"
	"order-service/pkg/grpc"
	"order-service/pkg/kafka"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/fx"
)

func main() {
	fx.New(
		// Infrastructure Module - provides common dependencies
		fx.Provide(
			NewTelemetry,
			NewLogger,
			NewValidator,
			NewConfig,
			NewAuthVerifier,
			app.NewGinEngine,
			NewHTTPServer,
			NewKafkaProducer,
			NewGRPCClients,
		),

		// Business Modules
		orders.Module,

		// Lifecycle Management
		fx.Invoke(RegisterHooks),
	).Run()
}

// NewTelemetry sets up OpenTelemetry and slog logging
func NewTelemetry(c *config.Config) (*telemetry.Telemetry, error) {
	return telemetry.Setup(context.Background(), telemetry.Config{
		ServiceName:    c.SerivceName,
		ServiceVersion: c.Version,
		Environment:    c.ENV,
		OTLPEndpoint:   c.OTel.ExporterOTLPEndpoint,
		OTLPInsecure:   c.OTel.ExporterOTLPInsecure,
		Stdout:         c.ENV == "development",
	})
}

// NewAuthVerifier creates the JWT verifier from application config
func NewAuthVerifier(c *config.Config) (*authpkg.Verifier, error) {
	return authpkg.NewVerifier(c.Auth)
}

// NewLogger returns the configured slog logger
func NewLogger(tel *telemetry.Telemetry) *slog.Logger {
	return tel.Logger
}

// NewValidator creates a validator instance
func NewValidator() *validator.Validate {
	return validator.New()
}

// NewConfig loads application configuration
func NewConfig() *config.Config {
	return config.MustLoad()
}

// NewHTTPServer creates an HTTP server with Gin engine
func NewHTTPServer(
	engine *gin.Engine,
	cfg *config.Config,
	logger *slog.Logger,
) *http.Server {
	addr := fmt.Sprintf(":%d", cfg.HTTPPort)

	logger.Info("Configuring HTTP server", "address", addr)

	return &http.Server{
		Addr:         addr,
		Handler:      engine,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

// NewKafkaProducer creates a Kafka producer
func NewKafkaProducer(cfg *config.Config, logger *slog.Logger) (*kafka.Producer, error) {
	logger.Info("Initializing Kafka producer", "brokers", cfg.Kafka.Brokers)

	producer, err := kafka.NewProducer(cfg.Kafka.Brokers)
	if err != nil {
		logger.Error("Failed to create Kafka producer", "error", err)
		return nil, err
	}

	return producer, nil
}

// NewGRPCClients creates gRPC clients for external services
func NewGRPCClients(cfg *config.Config, logger *slog.Logger) (*grpc.Clients, error) {
	logger.Info("Initializing gRPC clients",
		"payment_service", cfg.GRPC.PaymentService,
		"inventory_service", cfg.GRPC.InventoryService,
	)

	clients, err := grpc.NewClients(cfg)
	if err != nil {
		return nil, err
	}

	return clients, nil
}

// RegisterHooks registers application lifecycle hooks
func RegisterHooks(
	lc fx.Lifecycle,
	srv *http.Server,
	producer *kafka.Producer,
	temporalRuntime *place_order.TemporalRuntime,
	tel *telemetry.Telemetry,
	logger *slog.Logger,
	cfg *config.Config,
) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.Info("Starting application")

			if err := temporalRuntime.Start(); err != nil {
				return err
			}

			go func() {
				logger.Info("Starting HTTP server", "address", srv.Addr)
				if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					logger.Error("HTTP server failed", "error", err)
				}
			}()

			logger.Info("Application started successfully")
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("Shutting down application")

			logger.Info("Shutting down HTTP server")
			if err := srv.Shutdown(ctx); err != nil {
				logger.Error("HTTP server shutdown failed", "error", err)
				return err
			}

			logger.Info("Stopping Temporal runtime")
			temporalRuntime.Stop()

			logger.Info("Closing Kafka producer")
			producer.Close()

			if err := tel.Shutdown(context.Background()); err != nil {
				logger.Error("Failed to shutdown telemetry", "error", err)
			}

			logger.Info("Application stopped successfully")
			return nil
		},
	})
}
