package grpc

import (
	"fmt"
	"shared/proto/inventory"
	"shared/proto/payment"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Clients struct {
	Payment   payment.PaymentServiceClient
	Inventory inventory.InventoryServiceClient
}

func NewClients() (*Clients, error) {
	paymentConn, err := grpc.NewClient("payment-service:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to payment service: %w", err)
	}

	inventoryConn, err := grpc.NewClient("inventory-service:50052",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to inventory service: %w", err)
	}

	return &Clients{
		Payment:   payment.NewPaymentServiceClient(paymentConn),
		Inventory: inventory.NewInventoryServiceClient(inventoryConn),
	}, nil
}
