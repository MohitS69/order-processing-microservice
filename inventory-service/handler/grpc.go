package handler

import (
	"context"
	"fmt"
	"shared/proto/inventory"
)

type InventoryGrpcHandler struct {
	inventory.UnimplementedInventoryServiceServer
}

func NewInventoryGrpcHandler() *InventoryGrpcHandler {
	return &InventoryGrpcHandler{}
}

func (h *InventoryGrpcHandler) ReserveInventory(ctx context.Context, req *inventory.ReserveInventoryRequest) (*inventory.ReserveInventoryResponse, error) {
	fmt.Printf("Received ReserveInventory request for OrderID: %s, ProductID: %s, Quantity: %d\n", req.OrderId, req.ProductId, req.Quantity)
	return &inventory.ReserveInventoryResponse{
		InventoryId: "inv_12345",
	}, nil
}

func (h *InventoryGrpcHandler) ReleaseInventory(ctx context.Context, req *inventory.ReleaseInventoryRequest) (*inventory.ReleaseInventoryResponse, error) {
	fmt.Printf("Received ReleaseInventory request for InventoryID: %s\n", req.InventoryId)
	return &inventory.ReleaseInventoryResponse{
		InventoryId: req.InventoryId,
	}, nil
}
