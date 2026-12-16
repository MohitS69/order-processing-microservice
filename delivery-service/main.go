package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"shared/telemetry"
	"syscall"
	"time"

	"delivery-service/config"
	"delivery-service/consumer"
	"delivery-service/handler"
)

func main() {
	if err := run(); err != nil {
		slog.Error("service exited with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.MustLoad()

	tel, err := telemetry.Setup(context.Background(), telemetry.Config{
		ServiceName:    cfg.ServiceName,
		ServiceVersion: cfg.Version,
		Environment:    cfg.ENV,
		OTLPEndpoint:   cfg.OTel.ExporterOTLPEndpoint,
		OTLPInsecure:   cfg.OTel.ExporterOTLPInsecure,
		Stdout:         cfg.ENV == "development",
	})
	if err != nil {
		return err
	}
	defer func() {
		if err := tel.Shutdown(context.Background()); err != nil {
			slog.Error("failed to shutdown telemetry", "error", err)
		}
	}()

	logger := tel.Logger
	logger.Info("Starting service", "service", cfg.ServiceName)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	var kafkaConsumer *consumer.Consumer
	if len(cfg.Kafka.Brokers) > 0 {
		c, err := consumer.New(cfg.Kafka.Brokers, cfg.Kafka.OrderCreatedTopic, logger)
		if err != nil {
			logger.Warn("Kafka consumer disabled", "error", err)
		} else {
			kafkaConsumer = c
			defer kafkaConsumer.Close()
			go func() {
				if err := kafkaConsumer.Run(ctx); err != nil {
					logger.Error("Kafka consumer stopped", "error", err)
				}
			}()
		}
	}

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler: handler.NewHTTPHandler(cfg.ServiceName),
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	logger.Info("HTTP server listening", "port", cfg.HTTPPort)
	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		logger.Info("Shutting down server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return err
		}
		logger.Info("Shutdown complete")
		return nil
	}
}
