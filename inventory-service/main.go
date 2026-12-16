package main

import (
	"fmt"
	"inventory-service/config"
	"inventory-service/handler"
	"log"
	"net"
	"shared/proto/inventory"

	"google.golang.org/grpc"
)

func main() {
	cfg := config.MustLoad()
	log.Printf("Starting %s...", cfg.ServiceName)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPCPort))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// Create gRPC server
	grpcServer := grpc.NewServer()

	inventoryHandler := handler.NewInventoryGrpcHandler(cfg.Jitter)
	inventory.RegisterInventoryServiceServer(grpcServer, inventoryHandler)

	log.Printf("Inventory gRPC server listening on :%d", cfg.GRPCPort)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
