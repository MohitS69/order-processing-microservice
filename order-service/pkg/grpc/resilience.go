package grpc

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"order-service/pkg/config"
	"shared/proto/inventory"
	"shared/proto/payment"
	"shared/telemetry"
	"time"

	"github.com/afex/hystrix-go/hystrix"
	"go.opentelemetry.io/otel/attribute"
	"google.golang.org/grpc"
)

const (
	CommandInventoryReserve = "inventory.ReserveInventory"
	CommandInventoryRelease = "inventory.ReleaseInventory"
	CommandPaymentCharge    = "payment.ChargePayment"
	CommandPaymentRefund    = "payment.RefundPayment"
)

func ConfigureHystrix(cfg config.ResilienceConfig) {
	commandConfig := hystrix.CommandConfig{
		Timeout:                int(cfg.Timeout / time.Millisecond),
		MaxConcurrentRequests:  cfg.MaxConcurrentRequests,
		RequestVolumeThreshold: cfg.RequestVolumeThreshold,
		SleepWindow:            int(cfg.SleepWindow / time.Millisecond),
		ErrorPercentThreshold:  cfg.ErrorPercentThreshold,
	}
	for _, command := range []string{
		CommandInventoryReserve,
		CommandInventoryRelease,
		CommandPaymentCharge,
		CommandPaymentRefund,
	} {
		hystrix.ConfigureCommand(command, commandConfig)
	}
}

func callContext(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout <= 0 {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, timeout)
}

type retryPolicy struct {
	maxAttempts    int
	initialBackoff time.Duration
	maxBackoff     time.Duration
	multiplier     float64
	jitterFraction float64
}

func newRetryPolicy(cfg config.ResilienceConfig) retryPolicy {
	policy := retryPolicy{
		maxAttempts:    cfg.RetryMaxAttempts,
		initialBackoff: cfg.RetryInitialBackoff,
		maxBackoff:     cfg.RetryMaxBackoff,
		multiplier:     cfg.RetryBackoffMultiplier,
		jitterFraction: cfg.RetryJitterFraction,
	}
	if policy.maxAttempts < 1 {
		policy.maxAttempts = 1
	}
	if policy.initialBackoff <= 0 {
		policy.initialBackoff = 100 * time.Millisecond
	}
	if policy.maxBackoff <= 0 {
		policy.maxBackoff = policy.initialBackoff
	}
	if policy.multiplier <= 1 {
		policy.multiplier = 2
	}
	if policy.jitterFraction < 0 {
		policy.jitterFraction = 0
	}
	if policy.jitterFraction > 1 {
		policy.jitterFraction = 1
	}
	return policy
}

func (p retryPolicy) delay(retryIndex int) time.Duration {
	delay := float64(p.initialBackoff) * math.Pow(p.multiplier, float64(retryIndex))
	if delay > float64(p.maxBackoff) {
		delay = float64(p.maxBackoff)
	}
	if p.jitterFraction > 0 {
		jitterRange := delay * p.jitterFraction
		delay = delay - jitterRange + rand.Float64()*2*jitterRange
	}
	if delay <= 0 {
		return 0
	}
	return time.Duration(delay)
}

func sleepWithContext(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func shouldRetry(ctx context.Context, err error) bool {
	if err == nil {
		return false
	}
	if ctx.Err() != nil {
		return false
	}
	if errors.Is(err, hystrix.ErrCircuitOpen) || errors.Is(err, hystrix.ErrMaxConcurrency) {
		return false
	}
	return true
}

func executeResilient[T any](
	ctx context.Context,
	command string,
	errorPrefix string,
	policy retryPolicy,
	timeout time.Duration,
	call func(context.Context) (T, error),
) (T, error) {
	var zero T
	var lastErr error
	for attempt := 0; attempt < policy.maxAttempts; attempt++ {
		if attempt > 0 {
			if err := sleepWithContext(ctx, policy.delay(attempt-1)); err != nil {
				return zero, err
			}
		}

		var result T
		err := hystrix.DoC(ctx, command,
			func(ctx context.Context) error {
				callCtx, cancel := callContext(ctx, timeout)
				defer cancel()
				callCtx = telemetry.InjectGRPCContext(callCtx)
				var callErr error
				result, callErr = call(callCtx)
				return callErr
			},
			func(ctx context.Context, err error) error {
				return fmt.Errorf("%s: %w", errorPrefix, err)
			},
		)
		if err == nil {
			return result, nil
		}
		lastErr = err
		if !shouldRetry(ctx, err) {
			return zero, err
		}
	}
	return zero, lastErr
}

type ResilientInventoryClient struct {
	client  inventory.InventoryServiceClient
	timeout time.Duration
	retry   retryPolicy
}

func (c *ResilientInventoryClient) ReserveInventory(
	ctx context.Context,
	in *inventory.ReserveInventoryRequest,
	opts ...grpc.CallOption,
) (*inventory.ReserveInventoryResponse, error) {
	order := telemetry.OrderFromContext(ctx)
	orderID := in.OrderId
	if orderID == "" {
		orderID = order.OrderID
	}

	ctx, span := telemetry.StartClientSpan(ctx, "Reserve Inventory",
		attribute.String("rpc.system", "grpc"),
		attribute.String("rpc.method", "ReserveInventory"),
		attribute.String("order.id", orderID),
		attribute.String("product.id", in.ProductId),
		attribute.Int("order.quantity", int(in.Quantity)),
	)
	defer span.End()

	resp, err := executeResilient(ctx, CommandInventoryReserve, "inventory reserve failed", c.retry, c.timeout,
		func(callCtx context.Context) (*inventory.ReserveInventoryResponse, error) {
			return c.client.ReserveInventory(callCtx, in, opts...)
		},
	)
	if err != nil {
		telemetry.RecordSpanError(span, err)
		return nil, err
	}
	span.AddEvent("inventory.reserved")
	return resp, nil
}

func (c *ResilientInventoryClient) ReleaseInventory(
	ctx context.Context,
	in *inventory.ReleaseInventoryRequest,
	opts ...grpc.CallOption,
) (*inventory.ReleaseInventoryResponse, error) {
	order := telemetry.OrderFromContext(ctx)
	attrs := []attribute.KeyValue{
		attribute.String("rpc.system", "grpc"),
		attribute.String("rpc.method", "ReleaseInventory"),
	}
	if order.OrderID != "" {
		attrs = append(attrs, attribute.String("order.id", order.OrderID))
	}
	if order.ProductID != "" {
		attrs = append(attrs, attribute.String("product.id", order.ProductID))
	}
	if order.Quantity > 0 {
		attrs = append(attrs, attribute.Int("order.quantity", order.Quantity))
	}

	ctx, span := telemetry.StartClientSpan(ctx, "Release Inventory", attrs...)
	defer span.End()

	compensation, isCompensation := telemetry.CompensationFromContext(ctx)
	if isCompensation {
		span.SetAttributes(
			attribute.Bool("saga.compensation", true),
			attribute.String("compensation.operation", compensation),
		)
		span.AddEvent("saga.compensation.started")
	}

	resp, err := executeResilient(ctx, CommandInventoryRelease, "inventory release failed", c.retry, c.timeout,
		func(callCtx context.Context) (*inventory.ReleaseInventoryResponse, error) {
			return c.client.ReleaseInventory(callCtx, in, opts...)
		},
	)
	if err != nil {
		telemetry.RecordSpanError(span, err)
		if isCompensation {
			telemetry.RecordSagaCompensation(ctx, compensation, false)
		}
		return nil, err
	}
	span.AddEvent("inventory.released")
	if isCompensation {
		span.AddEvent("saga.compensation.completed")
		telemetry.RecordSagaCompensation(ctx, compensation, true)
	}
	return resp, nil
}

type ResilientPaymentClient struct {
	client  payment.PaymentServiceClient
	timeout time.Duration
	retry   retryPolicy
}

func (c *ResilientPaymentClient) ChargePayment(
	ctx context.Context,
	in *payment.ChargePaymentRequest,
	opts ...grpc.CallOption,
) (*payment.ChargePaymentResponse, error) {
	order := telemetry.OrderFromContext(ctx)
	orderID := in.OrderId
	if orderID == "" {
		orderID = order.OrderID
	}

	ctx, span := telemetry.StartClientSpan(ctx, "Charge Payment",
		attribute.String("rpc.system", "grpc"),
		attribute.String("rpc.method", "ChargePayment"),
		attribute.String("order.id", orderID),
		attribute.Int("payment.amount", int(in.Amount)),
	)
	defer span.End()

	resp, err := executeResilient(ctx, CommandPaymentCharge, "payment charge failed", c.retry, c.timeout,
		func(callCtx context.Context) (*payment.ChargePaymentResponse, error) {
			return c.client.ChargePayment(callCtx, in, opts...)
		},
	)
	if err != nil {
		telemetry.RecordSpanError(span, err)
		return nil, err
	}
	span.AddEvent("payment.charged")
	return resp, nil
}

func (c *ResilientPaymentClient) RefundPayment(
	ctx context.Context,
	in *payment.RefundPaymentRequest,
	opts ...grpc.CallOption,
) (*payment.RefundPaymentResponse, error) {
	order := telemetry.OrderFromContext(ctx)
	attrs := []attribute.KeyValue{
		attribute.String("rpc.system", "grpc"),
		attribute.String("rpc.method", "RefundPayment"),
	}
	if order.OrderID != "" {
		attrs = append(attrs, attribute.String("order.id", order.OrderID))
	}
	if order.Amount > 0 {
		attrs = append(attrs, attribute.Int("payment.amount", order.Amount))
	}

	ctx, span := telemetry.StartClientSpan(ctx, "Refund Payment", attrs...)
	defer span.End()

	compensation, isCompensation := telemetry.CompensationFromContext(ctx)
	if isCompensation {
		span.SetAttributes(
			attribute.Bool("saga.compensation", true),
			attribute.String("compensation.operation", compensation),
		)
		span.AddEvent("saga.compensation.started")
	}

	resp, err := executeResilient(ctx, CommandPaymentRefund, "payment refund failed", c.retry, c.timeout,
		func(callCtx context.Context) (*payment.RefundPaymentResponse, error) {
			return c.client.RefundPayment(callCtx, in, opts...)
		},
	)
	if err != nil {
		telemetry.RecordSpanError(span, err)
		if isCompensation {
			telemetry.RecordSagaCompensation(ctx, compensation, false)
		}
		return nil, err
	}
	span.AddEvent("payment.refunded")
	if isCompensation {
		span.AddEvent("saga.compensation.completed")
		telemetry.RecordSagaCompensation(ctx, compensation, true)
	}
	return resp, nil
}
