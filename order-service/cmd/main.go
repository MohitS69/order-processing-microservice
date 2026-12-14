package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"order-service/internal/orders"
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
			NewGinEngine,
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

// NewGinEngine creates and configures a Gin engine
func NewGinEngine(logger *zap.Logger) *gin.Engine {
	// Set Gin mode based on environment
	gin.SetMode(gin.ReleaseMode) // or read from config

	router := gin.New()

	// Add global middleware
	router.Use(gin.Recovery())
	router.Use(LoggerMiddleware(logger))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	return router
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

// LoggerMiddleware is a Gin middleware for logging
func LoggerMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)

		logger.Info("HTTP Request",
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", query),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", latency),
			zap.String("ip", c.ClientIP()),
		)
	}
}

// RegisterHooks registers application lifecycle hooks
func RegisterHooks(
	lc fx.Lifecycle,
	srv *http.Server,
	producer *kafka.Producer,
	logger *zap.Logger,
	cfg *config.Config,
) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.Info("Starting application")

			// Start HTTP server in background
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

			// Close Kafka producer
			logger.Info("Closing Kafka producer")
			producer.Close()

			// Shutdown HTTP server gracefully
			logger.Info("Shutting down HTTP server")
			if err := srv.Shutdown(ctx); err != nil {
				logger.Error("HTTP server shutdown failed", zap.Error(err))
				return err
			}

			logger.Info("Application stopped successfully")
			return nil
		},
	})
}
