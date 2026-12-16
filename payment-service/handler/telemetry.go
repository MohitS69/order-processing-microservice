package handler

import (
	"context"
	"shared/proto/payment"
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
	case *payment.ChargePaymentRequest:
		return "ChargePayment", []attribute.KeyValue{
			attribute.String("rpc.system", "grpc"),
			attribute.String("rpc.method", "ChargePayment"),
			attribute.String("order.id", r.OrderId),
			attribute.Int("payment.amount", int(r.Amount)),
		}
	case *payment.RefundPaymentRequest:
		attrs := []attribute.KeyValue{
			attribute.String("rpc.system", "grpc"),
			attribute.String("rpc.method", "RefundPayment"),
		}
		if orderID := telemetry.OrderFromContext(ctx).OrderID; orderID != "" {
			attrs = append(attrs, attribute.String("order.id", orderID))
		}
		return "RefundPayment", attrs
	default:
		return "PaymentService", []attribute.KeyValue{
			attribute.String("rpc.system", "grpc"),
		}
	}
}
