package grpc

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"

	"order-service/pkg/config"
	"shared/proto/inventory"
	"shared/proto/payment"

	"github.com/afex/hystrix-go/hystrix"
	"github.com/stretchr/testify/require"
	googleGrpc "google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type testPaymentServer struct {
	payment.UnimplementedPaymentServiceServer
	mu         sync.Mutex
	delay      time.Duration
	chargeErr  error
	chargeResp string
	failFirst  int
	calls      int
}

func (s *testPaymentServer) ChargePayment(ctx context.Context, req *payment.ChargePaymentRequest) (*payment.ChargePaymentResponse, error) {
	s.mu.Lock()
	s.calls++
	call := s.calls
	delay := s.delay
	chargeErr := s.chargeErr
	chargeResp := s.chargeResp
	failFirst := s.failFirst
	s.mu.Unlock()

	if delay > 0 {
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return nil, status.FromContextError(ctx.Err()).Err()
		case <-timer.C:
		}
	}
	if call <= failFirst {
		return nil, status.Error(codes.Unavailable, "transient payment failure")
	}
	if chargeErr != nil {
		return nil, chargeErr
	}
	return &payment.ChargePaymentResponse{PaymentId: chargeResp}, nil
}

func (s *testPaymentServer) setChargeErr(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.chargeErr = err
}

func (s *testPaymentServer) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

type testInventoryServer struct {
	inventory.UnimplementedInventoryServiceServer
}

func (s *testInventoryServer) ReserveInventory(ctx context.Context, req *inventory.ReserveInventoryRequest) (*inventory.ReserveInventoryResponse, error) {
	return &inventory.ReserveInventoryResponse{InventoryId: "inv-test"}, nil
}

func startTestServer(t *testing.T, register func(*googleGrpc.Server)) string {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	srv := googleGrpc.NewServer()
	register(srv)
	go func() {
		_ = srv.Serve(lis)
	}()
	t.Cleanup(srv.Stop)
	return lis.Addr().String()
}

func TestRetryPolicyDelay(t *testing.T) {
	policy := retryPolicy{
		maxAttempts:    3,
		initialBackoff: 100 * time.Millisecond,
		maxBackoff:     time.Second,
		multiplier:     2,
	}

	require.Equal(t, 100*time.Millisecond, policy.delay(0))
	require.Equal(t, 200*time.Millisecond, policy.delay(1))
	require.Equal(t, 400*time.Millisecond, policy.delay(2))
	require.Equal(t, 800*time.Millisecond, policy.delay(3))
	require.Equal(t, time.Second, policy.delay(4))

	policy.jitterFraction = 0.2
	delay := policy.delay(0)
	require.GreaterOrEqual(t, delay, 80*time.Millisecond)
	require.LessOrEqual(t, delay, 120*time.Millisecond)
}

func TestResilientClients(t *testing.T) {
	pay := &testPaymentServer{chargeResp: "pay-test"}
	payAddr := startTestServer(t, func(s *googleGrpc.Server) {
		payment.RegisterPaymentServiceServer(s, pay)
	})
	invAddr := startTestServer(t, func(s *googleGrpc.Server) {
		inventory.RegisterInventoryServiceServer(s, &testInventoryServer{})
	})

	newClients := func(timeout time.Duration, mutate ...func(*config.Config)) *Clients {
		hystrix.Flush()
		cfg := config.TestConfig()
		cfg.GRPC.PaymentService = payAddr
		cfg.GRPC.InventoryService = invAddr
		cfg.Resilience.Timeout = timeout
		cfg.Resilience.RetryMaxAttempts = 3
		cfg.Resilience.RetryInitialBackoff = 5 * time.Millisecond
		cfg.Resilience.RetryMaxBackoff = 20 * time.Millisecond
		cfg.Resilience.RetryJitterFraction = 0
		cfg.Resilience.RequestVolumeThreshold = 100
		cfg.Resilience.SleepWindow = 100 * time.Millisecond
		cfg.Resilience.ErrorPercentThreshold = 99
		for _, fn := range mutate {
			fn(cfg)
		}
		clients, err := NewClients(cfg)
		require.NoError(t, err)
		return clients
	}

	t.Run("calls payment and inventory services", func(t *testing.T) {
		clients := newClients(time.Second)

		chargeResp, err := clients.Payment.ChargePayment(context.Background(), &payment.ChargePaymentRequest{
			OrderId: "order-1",
			Amount:  100,
		})
		require.NoError(t, err)
		require.Equal(t, "pay-test", chargeResp.PaymentId)

		reserveResp, err := clients.Inventory.ReserveInventory(context.Background(), &inventory.ReserveInventoryRequest{
			OrderId:   "order-1",
			ProductId: "product-1",
			Quantity:  1,
		})
		require.NoError(t, err)
		require.Equal(t, "inv-test", reserveResp.InventoryId)
	})

	t.Run("returns fallback error after retries are exhausted", func(t *testing.T) {
		failingPay := &testPaymentServer{chargeErr: status.Error(codes.Unavailable, "payment down")}
		failingAddr := startTestServer(t, func(s *googleGrpc.Server) {
			payment.RegisterPaymentServiceServer(s, failingPay)
		})
		hystrix.Flush()
		cfg := config.TestConfig()
		cfg.GRPC.PaymentService = failingAddr
		cfg.GRPC.InventoryService = invAddr
		cfg.Resilience.Timeout = time.Second
		cfg.Resilience.RetryMaxAttempts = 3
		cfg.Resilience.RetryInitialBackoff = 5 * time.Millisecond
		cfg.Resilience.RetryMaxBackoff = 20 * time.Millisecond
		cfg.Resilience.RetryJitterFraction = 0
		cfg.Resilience.RequestVolumeThreshold = 100
		cfg.Resilience.ErrorPercentThreshold = 99
		clients, err := NewClients(cfg)
		require.NoError(t, err)

		_, err = clients.Payment.ChargePayment(context.Background(), &payment.ChargePaymentRequest{
			OrderId: "order-1",
			Amount:  100,
		})
		require.Error(t, err)
		require.Contains(t, err.Error(), "payment charge failed")
		require.Equal(t, 3, failingPay.callCount())
	})

	t.Run("retries transient failures with backoff until success", func(t *testing.T) {
		flakyPay := &testPaymentServer{chargeResp: "pay-after-retry", failFirst: 2}
		flakyAddr := startTestServer(t, func(s *googleGrpc.Server) {
			payment.RegisterPaymentServiceServer(s, flakyPay)
		})
		hystrix.Flush()
		cfg := config.TestConfig()
		cfg.GRPC.PaymentService = flakyAddr
		cfg.GRPC.InventoryService = invAddr
		cfg.Resilience.Timeout = time.Second
		cfg.Resilience.RetryMaxAttempts = 3
		cfg.Resilience.RetryInitialBackoff = 5 * time.Millisecond
		cfg.Resilience.RetryMaxBackoff = 20 * time.Millisecond
		cfg.Resilience.RetryJitterFraction = 0
		cfg.Resilience.RequestVolumeThreshold = 100
		cfg.Resilience.ErrorPercentThreshold = 99
		clients, err := NewClients(cfg)
		require.NoError(t, err)

		start := time.Now()
		resp, err := clients.Payment.ChargePayment(context.Background(), &payment.ChargePaymentRequest{
			OrderId: "order-1",
			Amount:  100,
		})
		require.NoError(t, err)
		require.Equal(t, "pay-after-retry", resp.PaymentId)
		require.Equal(t, 3, flakyPay.callCount())
		require.GreaterOrEqual(t, time.Since(start), 15*time.Millisecond)
	})

	t.Run("times out slow downstream call", func(t *testing.T) {
		slowPay := &testPaymentServer{chargeResp: "slow", delay: 500 * time.Millisecond}
		slowAddr := startTestServer(t, func(s *googleGrpc.Server) {
			payment.RegisterPaymentServiceServer(s, slowPay)
		})
		clients := newClients(100*time.Millisecond, func(cfg *config.Config) {
			cfg.GRPC.PaymentService = slowAddr
			cfg.Resilience.RetryMaxAttempts = 1
		})

		start := time.Now()
		_, err := clients.Payment.ChargePayment(context.Background(), &payment.ChargePaymentRequest{
			OrderId: "order-1",
			Amount:  100,
		})
		require.Error(t, err)
		require.Contains(t, err.Error(), "payment charge failed")
		require.Less(t, time.Since(start), 400*time.Millisecond)
	})
}
