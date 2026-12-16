package handler

import (
	"context"
	"fmt"
	"payment-service/config"
	"shared/jitter"
	"shared/proto/payment"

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
	if err := jitter.Delay(ctx, h.jitter.Enabled, h.jitter.Min, h.jitter.Max); err != nil {
		return nil, status.FromContextError(err).Err()
	}

	fmt.Printf("Received ChargePayment request for OrderID: %s, Amount: %d\n", req.OrderId, req.Amount)

	// Simulate payment processing
	paymentId := "pay_12345"

	return &payment.ChargePaymentResponse{
		PaymentId: paymentId,
	}, nil
}

func (h *PaymentGrpcHandler) RefundPayment(ctx context.Context, req *payment.RefundPaymentRequest) (*payment.RefundPaymentResponse, error) {
	if err := jitter.Delay(ctx, h.jitter.Enabled, h.jitter.Min, h.jitter.Max); err != nil {
		return nil, status.FromContextError(err).Err()
	}

	fmt.Printf("Received RefundPayment request for PaymentID: %s\n", req.PaymentId)

	// Simulate refund processing
	return &payment.RefundPaymentResponse{
		PaymentId: req.PaymentId,
	}, nil
}
