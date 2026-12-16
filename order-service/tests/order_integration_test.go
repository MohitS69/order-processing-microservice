package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"sync"
	"testing"
	"time"

	"order-service/internal/orders/features/place_order"
	"order-service/internal/orders/features/place_order/command"
	"order-service/internal/orders/repos"
	"order-service/pkg/config"
	grpcclients "order-service/pkg/grpc"
	"order-service/pkg/kafka"
	"shared/events"
	"shared/proto/inventory"
	"shared/proto/payment"

	"github.com/afex/hystrix-go/hystrix"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/go-connections/nat"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeInventory struct {
	inventory.UnimplementedInventoryServiceServer
	mu           sync.Mutex
	reserveCalls int
	releaseCalls int
	releasedID   string
}

func (f *fakeInventory) ReserveInventory(ctx context.Context, req *inventory.ReserveInventoryRequest) (*inventory.ReserveInventoryResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reserveCalls++
	return &inventory.ReserveInventoryResponse{InventoryId: "inv_test_123"}, nil
}

func (f *fakeInventory) ReleaseInventory(ctx context.Context, req *inventory.ReleaseInventoryRequest) (*inventory.ReleaseInventoryResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.releaseCalls++
	f.releasedID = req.InventoryId
	return &inventory.ReleaseInventoryResponse{InventoryId: req.InventoryId}, nil
}

func (f *fakeInventory) calls() (reserve, release int, releasedID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reserveCalls, f.releaseCalls, f.releasedID
}

type fakePayment struct {
	payment.UnimplementedPaymentServiceServer
	mu          sync.Mutex
	chargeCalls int
	refundCalls int
	refundedID  string
	chargeErr   error
}

func (f *fakePayment) ChargePayment(ctx context.Context, req *payment.ChargePaymentRequest) (*payment.ChargePaymentResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.chargeCalls++
	if f.chargeErr != nil {
		return nil, f.chargeErr
	}
	return &payment.ChargePaymentResponse{PaymentId: "pay_test_123"}, nil
}

func (f *fakePayment) RefundPayment(ctx context.Context, req *payment.RefundPaymentRequest) (*payment.RefundPaymentResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refundCalls++
	f.refundedID = req.PaymentId
	return &payment.RefundPaymentResponse{PaymentId: req.PaymentId}, nil
}

func (f *fakePayment) calls() (charge, refund int, refundedID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.chargeCalls, f.refundCalls, f.refundedID
}

func startGRPCServer(t *testing.T, register func(*grpc.Server)) string {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	srv := grpc.NewServer()
	register(srv)
	go func() {
		_ = srv.Serve(lis)
	}()
	t.Cleanup(srv.GracefulStop)
	return lis.Addr().String()
}

func startKafka(t *testing.T) []string {
	t.Helper()

	defer func() {
		if r := recover(); r != nil {
			t.Skipf("docker provider is unavailable; skipping integration test: %v", r)
		}
	}()

	probe, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	hostPort := probe.Addr().(*net.TCPAddr).Port
	require.NoError(t, probe.Close())
	portStr := strconv.Itoa(hostPort)

	ctx := context.Background()
	req := testcontainers.ContainerRequest{
		Image:        "apache/kafka:4.3.1",
		ExposedPorts: []string{"9092/tcp"},
		Env: map[string]string{
			"KAFKA_NODE_ID":                                  "1",
			"KAFKA_PROCESS_ROLES":                            "broker,controller",
			"KAFKA_LISTENERS":                                "EXTERNAL://:9092,CONTROLLER://:9093",
			"KAFKA_ADVERTISED_LISTENERS":                     fmt.Sprintf("EXTERNAL://localhost:%s", portStr),
			"KAFKA_LISTENER_SECURITY_PROTOCOL_MAP":           "EXTERNAL:PLAINTEXT,CONTROLLER:PLAINTEXT",
			"KAFKA_INTER_BROKER_LISTENER_NAME":               "EXTERNAL",
			"KAFKA_CONTROLLER_LISTENER_NAMES":                "CONTROLLER",
			"KAFKA_CONTROLLER_QUORUM_VOTERS":                 "1@localhost:9093",
			"KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR":         "1",
			"KAFKA_TRANSACTION_STATE_LOG_REPLICATION_FACTOR": "1",
			"KAFKA_TRANSACTION_STATE_LOG_MIN_ISR":            "1",
			"KAFKA_GROUP_INITIAL_REBALANCE_DELAY_MS":         "0",
			"KAFKA_NUM_PARTITIONS":                           "1",
			"KAFKA_AUTO_CREATE_TOPICS_ENABLE":                "true",
		},
		WaitingFor: wait.ForListeningPort("9092/tcp").WithStartupTimeout(90 * time.Second),
		HostConfigModifier: func(hc *container.HostConfig) {
			hc.PortBindings = nat.PortMap{
				nat.Port("9092/tcp"): []nat.PortBinding{{
					HostIP:   "127.0.0.1",
					HostPort: portStr,
				}},
			}
		},
	}

	ctr, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, ctr.Terminate(context.Background()))
	})

	brokers := []string{fmt.Sprintf("localhost:%s", portStr)}
	waitForKafka(t, brokers)
	return brokers
}

func waitForKafka(t *testing.T, brokers []string) {
	t.Helper()

	deadline := time.Now().Add(60 * time.Second)
	for {
		client, err := kgo.NewClient(kgo.SeedBrokers(brokers...), kgo.RequestTimeoutOverhead(2*time.Second))
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			err = client.Ping(ctx)
			cancel()
			client.Close()
			if err == nil {
				return
			}
		}
		if time.Now().After(deadline) {
			require.NoError(t, err, "kafka broker did not become ready")
		}
		time.Sleep(250 * time.Millisecond)
	}
}

func testConfig(brokers []string, inventoryAddr, paymentAddr string) *config.Config {
	cfg := config.TestConfig()
	cfg.Kafka.Brokers = brokers
	cfg.GRPC.InventoryService = inventoryAddr
	cfg.GRPC.PaymentService = paymentAddr
	cfg.Resilience.Timeout = 2 * time.Second
	return cfg
}

func newPlaceOrderHandler(t *testing.T, cfg *config.Config) (*command.PlaceOrderHandler, *kafka.Producer) {
	t.Helper()

	clients, err := grpcclients.NewClients(cfg)
	require.NoError(t, err)

	producer, err := kafka.NewProducer(cfg.Kafka.Brokers)
	require.NoError(t, err)
	t.Cleanup(producer.Close)

	orchestrator := place_order.NewPlaceOrderOrchestrator(producer, clients)
	repo := repos.NewInMemoryOrderRepository()
	return command.NewPlaceOrderHandler(repo, orchestrator), producer
}

func waitForKafkaRecord(t *testing.T, brokers []string, topic string, match func(*kgo.Record) bool) *kgo.Record {
	t.Helper()

	consumer, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.ConsumeTopics(topic),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
	)
	require.NoError(t, err)
	defer consumer.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	for {
		fetches := consumer.PollFetches(ctx)
		if ctx.Err() != nil {
			t.Fatalf("timed out waiting for record on topic %s", topic)
		}
		if errs := fetches.Errors(); len(errs) > 0 {
			for _, fetchErr := range errs {
				if fetchErr.Err != context.Canceled && fetchErr.Err != context.DeadlineExceeded {
					t.Logf("fetch error: %v", fetchErr.Err)
				}
			}
		}
		var found *kgo.Record
		fetches.EachRecord(func(record *kgo.Record) {
			if found == nil && match(record) {
				found = record
			}
		})
		if found != nil {
			return found
		}
	}
}

func TestPlaceOrderSagaIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	brokers := startKafka(t)

	t.Run("places order and publishes order.created", func(t *testing.T) {
		hystrix.Flush()

		inv := &fakeInventory{}
		pay := &fakePayment{}
		invAddr := startGRPCServer(t, func(s *grpc.Server) { inventory.RegisterInventoryServiceServer(s, inv) })
		payAddr := startGRPCServer(t, func(s *grpc.Server) { payment.RegisterPaymentServiceServer(s, pay) })

		cfg := testConfig(brokers, invAddr, payAddr)
		handler, _ := newPlaceOrderHandler(t, cfg)

		resp, err := handler.Handle(context.Background(), command.NewPlaceOrderCommand("product-1", 2, 500))
		require.NoError(t, err)
		require.NotEmpty(t, resp.OrderId)

		record := waitForKafkaRecord(t, brokers, "order.created", func(r *kgo.Record) bool {
			var event events.OrderCreatedEvent
			return json.Unmarshal(r.Value, &event) == nil && event.OrderId == resp.OrderId
		})

		var event events.OrderCreatedEvent
		require.NoError(t, json.Unmarshal(record.Value, &event))
		require.Equal(t, resp.OrderId, event.OrderId)
		require.Equal(t, "product-1", event.ProductId)
		require.Equal(t, int32(2), event.Quantity)
		require.Equal(t, int32(500), event.Amount)
		require.Equal(t, "inv_test_123", event.ReservationId)
		require.Equal(t, "pay_test_123", event.TransactionId)

		reserveCalls, releaseCalls, _ := inv.calls()
		chargeCalls, refundCalls, _ := pay.calls()
		require.Equal(t, 1, reserveCalls)
		require.Equal(t, 0, releaseCalls)
		require.Equal(t, 1, chargeCalls)
		require.Equal(t, 0, refundCalls)
	})

	t.Run("compensates inventory and publishes order.failed when payment fails", func(t *testing.T) {
		hystrix.Flush()

		inv := &fakeInventory{}
		pay := &fakePayment{chargeErr: status.Error(codes.Unavailable, "payment unavailable")}
		invAddr := startGRPCServer(t, func(s *grpc.Server) { inventory.RegisterInventoryServiceServer(s, inv) })
		payAddr := startGRPCServer(t, func(s *grpc.Server) { payment.RegisterPaymentServiceServer(s, pay) })

		cfg := testConfig(brokers, invAddr, payAddr)
		handler, _ := newPlaceOrderHandler(t, cfg)

		_, err := handler.Handle(context.Background(), command.NewPlaceOrderCommand("product-2", 1, 250))
		require.Error(t, err)
		require.Contains(t, err.Error(), "payment")

		reserveCalls, releaseCalls, releasedID := inv.calls()
		require.Equal(t, 1, reserveCalls)
		require.Equal(t, 1, releaseCalls)
		require.Equal(t, "inv_test_123", releasedID)

		chargeCalls, refundCalls, _ := pay.calls()
		require.Equal(t, 3, chargeCalls)
		require.Equal(t, 0, refundCalls)
	})
}
