package main

import (
	"inventory-service/handler"
	"log"
	"net"
	"shared/proto/inventory"

	"google.golang.org/grpc"
)

func main() {
	log.Println("Starting Inventory Service...")

	lis, err := net.Listen("tcp", ":6001")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// Create gRPC server
	grpcServer := grpc.NewServer()

	inventoryHandler := handler.NewInventoryGrpcHandler()
	inventory.RegisterInventoryServiceServer(grpcServer, inventoryHandler)

	log.Printf("Inventory gRPC server listening on :50052")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
