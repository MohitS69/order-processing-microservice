package grpc

import (
	"fmt"
	"order-service/pkg/config"
	"shared/proto/inventory"
	"shared/proto/payment"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Clients struct {
	Payment   payment.PaymentServiceClient
	Inventory inventory.InventoryServiceClient
}

func NewClients(cfg *config.Config) (*Clients, error) {
	paymentConn, err := grpc.NewClient(cfg.GRPC.PaymentService,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to payment service: %w", err)
	}

	inventoryConn, err := grpc.NewClient(cfg.GRPC.InventoryService,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to inventory service: %w", err)
	}

	return &Clients{
		Payment:   payment.NewPaymentServiceClient(paymentConn),
		Inventory: inventory.NewInventoryServiceClient(inventoryConn),
	}, nil
}
