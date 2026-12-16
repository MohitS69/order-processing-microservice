package handler

import (
	"context"
	"inventory-service/config"
	"shared/proto/inventory"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestInventoryHandlerJitter(t *testing.T) {
	t.Run("responds without delay when jitter is disabled", func(t *testing.T) {
		h := NewInventoryGrpcHandler(config.JitterConfig{Enabled: false})
		start := time.Now()
		resp, err := h.ReserveInventory(context.Background(), &inventory.ReserveInventoryRequest{
			OrderId:   "order-1",
			ProductId: "product-1",
			Quantity:  1,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.InventoryId == "" {
			t.Fatal("expected inventory id")
		}
		if time.Since(start) > 50*time.Millisecond {
			t.Fatal("expected disabled jitter to return immediately")
		}
	})

	t.Run("respects context deadline while jittering", func(t *testing.T) {
		h := NewInventoryGrpcHandler(config.JitterConfig{
			Enabled: true,
			Min:     200 * time.Millisecond,
			Max:     200 * time.Millisecond,
		})
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
		defer cancel()

		_, err := h.ReserveInventory(ctx, &inventory.ReserveInventoryRequest{OrderId: "order-1"})
		if status.Code(err) != codes.DeadlineExceeded {
			t.Fatalf("got error: %v, want code: %v", err, codes.DeadlineExceeded)
		}
	})
}
