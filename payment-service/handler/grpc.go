package handler

import (
	"context"
	"log/slog"
	"payment-service/config"
	"shared/jitter"
	"shared/proto/payment"
	"shared/telemetry"
	"time"

	"google.golang.org/grpc/status"
)

type PaymentGrpcHandler struct {
	payment.UnimplementedPaymentServiceServer
	jitter config.JitterConfig
}

func NewPaymentGrpcHandler(cfg config.JitterConfig) *PaymentGrpcHandler {
	return &PaymentGrpcHandler{jitter: cfg}
}

func (h *PaymentGrpcHandler) ChargePayment(ctx context.Context, req *payment.ChargePaymentRequest) (*payment.ChargePaymentResponse, error) {
	start := time.Now()
	if err := jitter.Delay(ctx, h.jitter.Enabled, h.jitter.Min, h.jitter.Max); err != nil {
		telemetry.RecordPaymentCharge(ctx, time.Since(start), false)
		return nil, status.FromContextError(err).Err()
	}

	slog.InfoContext(ctx, "Received ChargePayment request",
		"order_id", req.OrderId,
		"amount", req.Amount,
	)

	paymentId := "pay_12345"
	telemetry.AddEvent(ctx, "payment.charged")
	telemetry.RecordPaymentCharge(ctx, time.Since(start), true)

	return &payment.ChargePaymentResponse{
		PaymentId: paymentId,
	}, nil
}

func (h *PaymentGrpcHandler) RefundPayment(ctx context.Context, req *payment.RefundPaymentRequest) (*payment.RefundPaymentResponse, error) {
	if err := jitter.Delay(ctx, h.jitter.Enabled, h.jitter.Min, h.jitter.Max); err != nil {
		telemetry.RecordPaymentRefund(ctx, false)
		return nil, status.FromContextError(err).Err()
	}

	slog.InfoContext(ctx, "Received RefundPayment request", "payment_id", req.PaymentId)

	telemetry.AddEvent(ctx, "payment.refunded")
	telemetry.RecordPaymentRefund(ctx, true)

	return &payment.RefundPaymentResponse{
		PaymentId: req.PaymentId,
	}, nil
}
