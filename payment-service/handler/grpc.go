package handler

import (
	"context"
	"fmt"
	"shared/proto/payment"
)

type PaymentGrpcHandler struct {
	payment.UnimplementedPaymentServiceServer
}

func NewPaymentGrpcHandler() *PaymentGrpcHandler {
	return &PaymentGrpcHandler{}
}

func (h *PaymentGrpcHandler) ChargePayment(ctx context.Context, req *payment.ChargePaymentRequest) (*payment.ChargePaymentResponse, error) {
	fmt.Printf("Received ChargePayment request for OrderID: %s, Amount: %d\n", req.OrderId, req.Amount)

	// Simulate payment processing
	paymentId := "pay_12345"

	return &payment.ChargePaymentResponse{
		PaymentId: paymentId,
	}, nil
}

func (h *PaymentGrpcHandler) RefundPayment(ctx context.Context, req *payment.RefundPaymentRequest) (*payment.RefundPaymentResponse, error) {
	fmt.Printf("Received RefundPayment request for PaymentID: %s\n", req.PaymentId)

	// Simulate refund processing
	return &payment.RefundPaymentResponse{
		PaymentId: req.PaymentId,
	}, nil
}
