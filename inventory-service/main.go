package main

import (
	"context"
	"inventory-service/handler"
	"log"
	"net"
	"shared/otel"
	"shared/proto/inventory"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
)

func main() {
	log.Println("Starting Inventory Service...")

	// Setup OpenTelemetry
	tp, err := otel.SetupOtelSDK(otel.SetupPayload{
		ServiceName:    "inventory-service",
		ServiceVersion: "1.0.0",
	})
	if err != nil {
		log.Fatalf("failed to setup otel: %v", err)
	}
	defer tp.Shutdown(context.Background())

	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// Create gRPC server with instrumentation
	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()), // Add this for server tracing
	)

	inventoryHandler := handler.NewInventoryGrpcHandler()
	inventory.RegisterInventoryServiceServer(grpcServer, inventoryHandler)

	log.Printf("Inventory gRPC server listening on :50052")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
