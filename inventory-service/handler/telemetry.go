package handler

import (
	"context"
	"shared/proto/inventory"
	"shared/telemetry"

	"go.opentelemetry.io/otel/attribute"
	"google.golang.org/grpc"
)

func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		ctx = telemetry.ExtractGRPCContext(ctx)
		operation, attrs := operationInfo(ctx, req)
		ctx, span := telemetry.StartRPCServerSpan(ctx, operation, attrs...)
		resp, err := handler(ctx, req)
		telemetry.EndSpan(span, err)
		return resp, err
	}
}

func operationInfo(ctx context.Context, req any) (string, []attribute.KeyValue) {
	switch r := req.(type) {
	case *inventory.ReserveInventoryRequest:
		return "ReserveInventory", []attribute.KeyValue{
			attribute.String("rpc.system", "grpc"),
			attribute.String("rpc.method", "ReserveInventory"),
			attribute.String("order.id", r.OrderId),
			attribute.String("product.id", r.ProductId),
			attribute.Int("order.quantity", int(r.Quantity)),
		}
	case *inventory.ReleaseInventoryRequest:
		attrs := []attribute.KeyValue{
			attribute.String("rpc.system", "grpc"),
			attribute.String("rpc.method", "ReleaseInventory"),
		}
		if orderID := telemetry.OrderFromContext(ctx).OrderID; orderID != "" {
			attrs = append(attrs, attribute.String("order.id", orderID))
		}
		return "ReleaseInventory", attrs
	default:
		return "InventoryService", []attribute.KeyValue{
			attribute.String("rpc.system", "grpc"),
		}
	}
}
