package main

import (
	"log"
	"net"
	"payment-service/handler"
	"shared/proto/payment"

	"google.golang.org/grpc"
)

func main() {
	log.Println("Starting Payment Service...")

	lis, err := net.Listen("tcp", ":6000")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// Create gRPC server
	grpcServer := grpc.NewServer()

	paymentHandler := handler.NewPaymentGrpcHandler()
	payment.RegisterPaymentServiceServer(grpcServer, paymentHandler)

	log.Printf("Payment gRPC server listening on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
