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

func (h *PaymentGrpcHandler) ReservePayment(ctx context.Context, req *payment.ReservePaymentRequest) (*payment.ReservePaymentResponse, error) {
	fmt.Printf("Received ReservePayment request for OrderID: %s, Amount: %s\n", req.OrderId, req.Amount)
	return &payment.ReservePaymentResponse{
		PaymentId: "pay_12345",
	}, nil
}

func (h *PaymentGrpcHandler) RefundPayment(ctx context.Context, req *payment.RefundPaymentRequest) (*payment.RefundPaymentResponse, error) {
	fmt.Printf("Received RefundPayment request for PaymentID: %s\n", req.PaymentId)
	return &payment.RefundPaymentResponse{
		PaymentId: req.PaymentId,
	}, nil
}
