package main

import (
	"context"
	"log"
	"net"
	"payment-service/handler"
	"shared/otel"
	"shared/proto/payment"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
)

func main() {
	log.Println("Starting Payment Service...")

	// Setup OpenTelemetry
	tp, err := otel.SetupOtelSDK(otel.SetupPayload{
		ServiceName:    "payment-service",
		ServiceVersion: "1.0.0",
	})
	if err != nil {
		log.Fatalf("failed to setup otel: %v", err)
	}
	defer tp.Shutdown(context.Background())

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// Create gRPC server with instrumentation
	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()), // Add this for server tracing
	)

	paymentHandler := handler.NewPaymentGrpcHandler()
	payment.RegisterPaymentServiceServer(grpcServer, paymentHandler)

	log.Printf("Payment gRPC server listening on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
