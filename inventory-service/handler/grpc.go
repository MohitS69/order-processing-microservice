package handler

import (
	"context"
	"fmt"
	"inventory-service/config"
	"shared/jitter"
	"shared/proto/inventory"

	"google.golang.org/grpc/status"
)

type InventoryGrpcHandler struct {
	inventory.UnimplementedInventoryServiceServer
	jitter config.JitterConfig
}

func NewInventoryGrpcHandler(cfg config.JitterConfig) *InventoryGrpcHandler {
	return &InventoryGrpcHandler{jitter: cfg}
}

func (h *InventoryGrpcHandler) ReserveInventory(ctx context.Context, req *inventory.ReserveInventoryRequest) (*inventory.ReserveInventoryResponse, error) {
	if err := jitter.Delay(ctx, h.jitter.Enabled, h.jitter.Min, h.jitter.Max); err != nil {
		return nil, status.FromContextError(err).Err()
	}

	fmt.Printf("Received ReserveInventory request for OrderID: %s, ProductID: %s, Quantity: %d\n", req.OrderId, req.ProductId, req.Quantity)

	// Simulate inventory reservation
	inventoryId := "inv_12345"

	return &inventory.ReserveInventoryResponse{
		InventoryId: inventoryId,
	}, nil
}

func (h *InventoryGrpcHandler) ReleaseInventory(ctx context.Context, req *inventory.ReleaseInventoryRequest) (*inventory.ReleaseInventoryResponse, error) {
	if err := jitter.Delay(ctx, h.jitter.Enabled, h.jitter.Min, h.jitter.Max); err != nil {
		return nil, status.FromContextError(err).Err()
	}

	fmt.Printf("Received ReleaseInventory request for InventoryID: %s\n", req.InventoryId)

	// Simulate inventory release
	return &inventory.ReleaseInventoryResponse{
		InventoryId: req.InventoryId,
	}, nil
}
