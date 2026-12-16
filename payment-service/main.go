package main

import (
	"fmt"
	"log"
	"net"
	"payment-service/config"
	"payment-service/handler"
	"shared/proto/payment"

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

	paymentHandler := handler.NewPaymentGrpcHandler(cfg.Jitter)
	payment.RegisterPaymentServiceServer(grpcServer, paymentHandler)

	log.Printf("Payment gRPC server listening on :%d", cfg.GRPCPort)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
