package handler

import (
	"context"
	"inventory-service/config"
	"log/slog"
	"shared/jitter"
	"shared/proto/inventory"
	"shared/telemetry"
	"time"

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
	start := time.Now()
	if err := jitter.Delay(ctx, h.jitter.Enabled, h.jitter.Min, h.jitter.Max); err != nil {
		telemetry.RecordInventoryReservation(ctx, time.Since(start), false)
		return nil, status.FromContextError(err).Err()
	}

	slog.InfoContext(ctx, "Received ReserveInventory request",
		"order_id", req.OrderId,
		"product_id", req.ProductId,
		"quantity", req.Quantity,
	)

	inventoryId := "inv_12345"
	telemetry.AddEvent(ctx, "inventory.reserved")
	telemetry.RecordInventoryReservation(ctx, time.Since(start), true)

	return &inventory.ReserveInventoryResponse{
		InventoryId: inventoryId,
	}, nil
}

func (h *InventoryGrpcHandler) ReleaseInventory(ctx context.Context, req *inventory.ReleaseInventoryRequest) (*inventory.ReleaseInventoryResponse, error) {
	if err := jitter.Delay(ctx, h.jitter.Enabled, h.jitter.Min, h.jitter.Max); err != nil {
		telemetry.RecordInventoryRelease(ctx, false)
		return nil, status.FromContextError(err).Err()
	}

	slog.InfoContext(ctx, "Received ReleaseInventory request", "inventory_id", req.InventoryId)

	telemetry.AddEvent(ctx, "inventory.released")
	telemetry.RecordInventoryRelease(ctx, true)

	return &inventory.ReleaseInventoryResponse{
		InventoryId: req.InventoryId,
	}, nil
}
