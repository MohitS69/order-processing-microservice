package tests

import (
	"encoding/json"
	"testing"

	"order-service/internal/orders/features/place_order"
	grpcclients "order-service/pkg/grpc"
	"order-service/pkg/kafka"
	"shared/events"
	"shared/proto/inventory"
	"shared/proto/payment"

	"github.com/afex/hystrix-go/hystrix"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.temporal.io/sdk/testsuite"
	googleGrpc "google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestPlaceOrderTemporalWorkflowSuccess(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	brokers := startKafka(t)
	hystrix.Flush()

	inv := &fakeInventory{}
	pay := &fakePayment{}
	invAddr := startGRPCServer(t, func(s *googleGrpc.Server) {
		inventory.RegisterInventoryServiceServer(s, inv)
	})
	payAddr := startGRPCServer(t, func(s *googleGrpc.Server) {
		payment.RegisterPaymentServiceServer(s, pay)
	})

	cfg := testConfig(brokers, invAddr, payAddr)
	clients, err := grpcclients.NewClients(cfg)
	require.NoError(t, err)
	producer, err := kafka.NewProducer(cfg.Kafka.Brokers)
	require.NoError(t, err)
	t.Cleanup(producer.Close)

	input := place_order.PlaceOrderWorkflowInput{
		OrderId:   "order-temporal-success",
		ProductId: "product-temporal",
		Quantity:  2,
		Amount:    400,
	}

	suite := &testsuite.WorkflowTestSuite{}
	env := suite.NewTestWorkflowEnvironment()
	env.RegisterWorkflow(place_order.PlaceOrderWorkflow)
	env.RegisterActivity(place_order.NewActivities(producer, clients))
	env.ExecuteWorkflow(place_order.PlaceOrderWorkflow, input)

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())

	var result place_order.PlaceOrderWorkflowResult
	require.NoError(t, env.GetWorkflowResult(&result))
	require.Equal(t, input.OrderId, result.OrderId)
	require.Equal(t, "inv_test_123", result.ReservationId)
	require.Equal(t, "pay_test_123", result.TransactionId)

	record := waitForKafkaRecord(t, brokers, "order.created", func(r *kgo.Record) bool {
		var event events.OrderCreatedEvent
		return json.Unmarshal(r.Value, &event) == nil && event.OrderId == input.OrderId
	})
	var event events.OrderCreatedEvent
	require.NoError(t, json.Unmarshal(record.Value, &event))
	require.Equal(t, "product-temporal", event.ProductId)
	require.Equal(t, int32(2), event.Quantity)
	require.Equal(t, int32(400), event.Amount)
	require.Equal(t, "inv_test_123", event.ReservationId)
	require.Equal(t, "pay_test_123", event.TransactionId)

	reserveCalls, releaseCalls, _ := inv.calls()
	chargeCalls, refundCalls, _ := pay.calls()
	require.Equal(t, 1, reserveCalls)
	require.Equal(t, 0, releaseCalls)
	require.Equal(t, 1, chargeCalls)
	require.Equal(t, 0, refundCalls)
}

func TestPlaceOrderTemporalWorkflowCompensatesOnPaymentFailure(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	brokers := startKafka(t)
	hystrix.Flush()

	inv := &fakeInventory{}
	pay := &fakePayment{chargeErr: status.Error(codes.Unavailable, "payment unavailable")}
	invAddr := startGRPCServer(t, func(s *googleGrpc.Server) {
		inventory.RegisterInventoryServiceServer(s, inv)
	})
	payAddr := startGRPCServer(t, func(s *googleGrpc.Server) {
		payment.RegisterPaymentServiceServer(s, pay)
	})

	cfg := testConfig(brokers, invAddr, payAddr)
	clients, err := grpcclients.NewClients(cfg)
	require.NoError(t, err)
	producer, err := kafka.NewProducer(cfg.Kafka.Brokers)
	require.NoError(t, err)
	t.Cleanup(producer.Close)

	input := place_order.PlaceOrderWorkflowInput{
		OrderId:   "order-temporal-failure",
		ProductId: "product-temporal",
		Quantity:  1,
		Amount:    250,
	}

	suite := &testsuite.WorkflowTestSuite{}
	env := suite.NewTestWorkflowEnvironment()
	env.RegisterWorkflow(place_order.PlaceOrderWorkflow)
	env.RegisterActivity(place_order.NewActivities(producer, clients))
	env.ExecuteWorkflow(place_order.PlaceOrderWorkflow, input)

	require.True(t, env.IsWorkflowCompleted())
	require.Error(t, env.GetWorkflowError())

	reserveCalls, releaseCalls, releasedID := inv.calls()
	require.Equal(t, 1, reserveCalls)
	require.Equal(t, 1, releaseCalls)
	require.Equal(t, "inv_test_123", releasedID)

	chargeCalls, refundCalls, _ := pay.calls()
	require.Equal(t, 9, chargeCalls)
	require.Equal(t, 0, refundCalls)

	record := waitForKafkaRecord(t, brokers, "order.failed", func(r *kgo.Record) bool {
		var event events.OrderCreationFailedEvent
		return json.Unmarshal(r.Value, &event) == nil && event.OrderId == input.OrderId
	})
	var event events.OrderCreationFailedEvent
	require.NoError(t, json.Unmarshal(record.Value, &event))
	require.Contains(t, event.FailureReason, "payment")
}
