package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"shared/telemetry"
	"syscall"

	"inventory-service/config"
	"inventory-service/handler"
	"shared/proto/inventory"

	"google.golang.org/grpc"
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

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPCPort))
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(handler.UnaryServerInterceptor()))
	inventory.RegisterInventoryServiceServer(grpcServer, handler.NewInventoryGrpcHandler(cfg.Jitter))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		errCh <- grpcServer.Serve(lis)
	}()

	logger.Info("Inventory gRPC server listening", "port", cfg.GRPCPort)
	select {
	case err := <-errCh:
		if errors.Is(err, grpc.ErrServerStopped) {
			return nil
		}
		return err
	case <-ctx.Done():
		logger.Info("Shutting down server")
		grpcServer.GracefulStop()
		logger.Info("Shutdown complete")
		return nil
	}
}
