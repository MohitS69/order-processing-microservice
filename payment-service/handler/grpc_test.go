package handler

import (
	"context"
	"testing"
	"time"

	"payment-service/config"
	"shared/proto/payment"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestChargePayment(t *testing.T) {
	h := NewPaymentGrpcHandler(config.JitterConfig{})

	resp, err := h.ChargePayment(context.Background(), &payment.ChargePaymentRequest{
		OrderId: "order-123",
		Amount:  500,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.GetPaymentId() != "pay_12345" {
		t.Errorf("got payment id: %q, want: %q", resp.GetPaymentId(), "pay_12345")
	}
}

func TestChargePayment_ContextCanceled(t *testing.T) {
	h := NewPaymentGrpcHandler(config.JitterConfig{
		Enabled: true,
		Min:     time.Second,
		Max:     time.Second,
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := h.ChargePayment(ctx, &payment.ChargePaymentRequest{
		OrderId: "order-123",
		Amount:  500,
	})
	if status.Code(err) != codes.Canceled {
		t.Fatalf("got error: %v, want gRPC code %s", err, codes.Canceled)
	}
}

func TestRefundPayment(t *testing.T) {
	h := NewPaymentGrpcHandler(config.JitterConfig{})

	resp, err := h.RefundPayment(context.Background(), &payment.RefundPaymentRequest{
		PaymentId: "pay_12345",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.GetPaymentId() != "pay_12345" {
		t.Errorf("got payment id: %q, want: %q", resp.GetPaymentId(), "pay_12345")
	}
}

func TestRefundPayment_ContextCanceled(t *testing.T) {
	h := NewPaymentGrpcHandler(config.JitterConfig{
		Enabled: true,
		Min:     time.Second,
		Max:     time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()

	_, err := h.RefundPayment(ctx, &payment.RefundPaymentRequest{
		PaymentId: "pay_12345",
	})
	if status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("got error: %v, want gRPC code %s", err, codes.DeadlineExceeded)
	}
}
