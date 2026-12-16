package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"order-service/internal/orders"
	"order-service/internal/orders/features/place_order"
	"order-service/pkg/app"
	"order-service/pkg/config"
	"order-service/pkg/grpc"
	"order-service/pkg/kafka"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

func main() {
	fx.New(
		// Infrastructure Module - provides common dependencies
		fx.Provide(
			NewLogger,
			NewValidator,
			NewConfig,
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

// NewLogger creates a zap logger
func NewLogger(c *config.Config) *zap.Logger {
	return config.MustSetupLogger(c)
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
	logger *zap.Logger,
) *http.Server {
	addr := fmt.Sprintf(":%d", cfg.HTTPPort) // e.g., ":8080"

	logger.Info("Configuring HTTP server", zap.String("address", addr))

	return &http.Server{
		Addr:         addr,
		Handler:      engine,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

// NewKafkaProducer creates a Kafka producer
func NewKafkaProducer(cfg *config.Config, logger *zap.Logger) (*kafka.Producer, error) {
	logger.Info("Initializing Kafka producer", zap.Strings("brokers", cfg.Kafka.Brokers))

	producer, err := kafka.NewProducer(cfg.Kafka.Brokers)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	return producer, nil
}

// NewGRPCClients creates gRPC clients for external services
func NewGRPCClients(cfg *config.Config, logger *zap.Logger) (*grpc.Clients, error) {
	logger.Info("Initializing gRPC clients",
		zap.String("payment_service", cfg.GRPC.PaymentService),
		zap.String("inventory_service", cfg.GRPC.InventoryService),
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
	logger *zap.Logger,
	cfg *config.Config,
) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.Info("Starting application")

			if err := temporalRuntime.Start(); err != nil {
				return err
			}

			go func() {
				logger.Info("Starting HTTP server", zap.String("address", srv.Addr))
				if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					logger.Fatal("HTTP server failed", zap.Error(err))
				}
			}()

			logger.Info("Application started successfully")
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("Shutting down application")

			logger.Info("Shutting down HTTP server")
			if err := srv.Shutdown(ctx); err != nil {
				logger.Error("HTTP server shutdown failed", zap.Error(err))
				return err
			}

			logger.Info("Stopping Temporal runtime")
			temporalRuntime.Stop()

			logger.Info("Closing Kafka producer")
			producer.Close()

			logger.Info("Application stopped successfully")
			return nil
		},
	})
}
