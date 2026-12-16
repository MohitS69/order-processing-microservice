package grpc

import (
	"fmt"
	"order-service/pkg/config"
	"shared/proto/inventory"
	"shared/proto/payment"
	"time"

	googleGrpc "google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Clients struct {
	Payment   payment.PaymentServiceClient
	Inventory inventory.InventoryServiceClient
}

func NewClients(cfg *config.Config) (*Clients, error) {
	paymentConn, err := googleGrpc.NewClient(cfg.GRPC.PaymentService,
		googleGrpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to payment service: %w", err)
	}

	inventoryConn, err := googleGrpc.NewClient(cfg.GRPC.InventoryService,
		googleGrpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to inventory service: %w", err)
	}

	ConfigureHystrix(cfg.Resilience)

	timeout := cfg.Resilience.Timeout
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	policy := newRetryPolicy(cfg.Resilience)

	return &Clients{
		Payment: &ResilientPaymentClient{
			client:  payment.NewPaymentServiceClient(paymentConn),
			timeout: timeout,
			retry:   policy,
		},
		Inventory: &ResilientInventoryClient{
			client:  inventory.NewInventoryServiceClient(inventoryConn),
			timeout: timeout,
			retry:   policy,
		},
	}, nil
}
