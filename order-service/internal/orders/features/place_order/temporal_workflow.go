package place_order

import (
	"context"
	"encoding/json"
	"fmt"
	"shared/events"
	"shared/proto/inventory"
	"shared/proto/payment"
	"shared/telemetry"
	"time"

	"order-service/internal/orders/models"
	"order-service/pkg/grpc"
	"order-service/pkg/kafka"

	"go.opentelemetry.io/otel/attribute"
	temporal "go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	OrderCreatedTopic = "order.created"
	OrderFailedTopic  = "order.failed"
)

type PlaceOrderWorkflowInput struct {
	OrderId     string
	ProductId   string
	Quantity    int
	Amount      int
	TraceParent string
}

type PlaceOrderWorkflowResult struct {
	OrderId       string
	ReservationId string
	TransactionId string
	Status        string
}

type ReserveInventoryActivityInput struct {
	OrderId     string
	ProductId   string
	Quantity    int
	Amount      int
	TraceParent string
}

type ReserveInventoryActivityResult struct {
	InventoryId string
}

type ChargePaymentActivityInput struct {
	OrderId     string
	Amount      int
	TraceParent string
}

type ChargePaymentActivityResult struct {
	PaymentId string
}

type ReleaseInventoryActivityInput struct {
	InventoryID string
	OrderID     string
	ProductID   string
	Quantity    int
	Amount      int
	TraceParent string
}

type RefundPaymentActivityInput struct {
	PaymentID   string
	OrderID     string
	Amount      int
	TraceParent string
}

type PublishOrderCreatedActivityInput struct {
	Event       events.OrderCreatedEvent
	TraceParent string
}

type PublishOrderFailedActivityInput struct {
	Event       events.OrderCreationFailedEvent
	TraceParent string
}

type Activities struct {
	producer    *kafka.Producer
	grpcClients *grpc.Clients
}

func NewActivities(producer *kafka.Producer, grpcClients *grpc.Clients) *Activities {
	return &Activities{producer: producer, grpcClients: grpcClients}
}

func (a *Activities) ReserveInventoryActivity(ctx context.Context, input ReserveInventoryActivityInput) (ReserveInventoryActivityResult, error) {
	ctx = telemetry.ExtractTraceParent(ctx, input.TraceParent)
	ctx = telemetry.WithOrderContext(ctx, input.OrderId, input.ProductId, input.Quantity, input.Amount)
	resp, err := a.grpcClients.Inventory.ReserveInventory(ctx, &inventory.ReserveInventoryRequest{
		OrderId:   input.OrderId,
		ProductId: input.ProductId,
		Quantity:  int32(input.Quantity),
	})
	if err != nil {
		return ReserveInventoryActivityResult{}, fmt.Errorf("failed to reserve inventory: %w", err)
	}
	return ReserveInventoryActivityResult{InventoryId: resp.InventoryId}, nil
}

func (a *Activities) ReleaseInventoryActivity(ctx context.Context, input ReleaseInventoryActivityInput) error {
	ctx = telemetry.ExtractTraceParent(ctx, input.TraceParent)
	ctx = telemetry.WithOrderContext(ctx, input.OrderID, input.ProductID, input.Quantity, input.Amount)
	ctx = telemetry.WithCompensation(ctx, "release_inventory")
	_, err := a.grpcClients.Inventory.ReleaseInventory(ctx, &inventory.ReleaseInventoryRequest{
		InventoryId: input.InventoryID,
	})
	if err != nil {
		return fmt.Errorf("failed to release inventory: %w", err)
	}
	return nil
}

func (a *Activities) ChargePaymentActivity(ctx context.Context, input ChargePaymentActivityInput) (ChargePaymentActivityResult, error) {
	ctx = telemetry.ExtractTraceParent(ctx, input.TraceParent)
	ctx = telemetry.WithOrderContext(ctx, input.OrderId, "", 0, input.Amount)
	resp, err := a.grpcClients.Payment.ChargePayment(ctx, &payment.ChargePaymentRequest{
		OrderId: input.OrderId,
		Amount:  int32(input.Amount),
	})
	if err != nil {
		return ChargePaymentActivityResult{}, fmt.Errorf("failed to process payment: %w", err)
	}
	return ChargePaymentActivityResult{PaymentId: resp.PaymentId}, nil
}

func (a *Activities) RefundPaymentActivity(ctx context.Context, input RefundPaymentActivityInput) error {
	ctx = telemetry.ExtractTraceParent(ctx, input.TraceParent)
	ctx = telemetry.WithOrderContext(ctx, input.OrderID, "", 0, input.Amount)
	ctx = telemetry.WithCompensation(ctx, "refund_payment")
	_, err := a.grpcClients.Payment.RefundPayment(ctx, &payment.RefundPaymentRequest{
		PaymentId: input.PaymentID,
	})
	if err != nil {
		return fmt.Errorf("failed to refund payment: %w", err)
	}
	return nil
}

func (a *Activities) PublishOrderCreatedActivity(ctx context.Context, input PublishOrderCreatedActivityInput) error {
	event := input.Event
	ctx = telemetry.ExtractTraceParent(ctx, input.TraceParent)
	ctx = telemetry.WithOrderContext(ctx, event.OrderId, event.ProductId, int(event.Quantity), int(event.Amount))
	ctx, span := telemetry.StartProducerSpan(ctx, "Publish OrderCreated", OrderCreatedTopic, event.OrderId)
	defer span.End()

	payload, err := json.Marshal(event)
	if err != nil {
		telemetry.RecordSpanError(span, err)
		return fmt.Errorf("failed to marshal order created event: %w", err)
	}
	if err := a.producer.Publish(ctx, OrderCreatedTopic, []byte(event.OrderId), payload); err != nil {
		telemetry.RecordSpanError(span, err)
		return fmt.Errorf("failed to publish order created event: %w", err)
	}
	return nil
}

func (a *Activities) PublishOrderFailedActivity(ctx context.Context, input PublishOrderFailedActivityInput) error {
	event := input.Event
	ctx = telemetry.ExtractTraceParent(ctx, input.TraceParent)
	ctx = telemetry.WithOrderContext(ctx, event.OrderId, "", 0, 0)
	ctx = telemetry.WithCompensation(ctx, "publish_order_failed")
	ctx, span := telemetry.StartProducerSpan(ctx, "Publish OrderCreationFailed", OrderFailedTopic, event.OrderId,
		attribute.Bool("saga.compensation", true),
		attribute.String("compensation.operation", "publish_order_failed"),
		attribute.String("error.type", event.FailureReason),
	)
	defer span.End()
	telemetry.AddEvent(ctx, "saga.compensation.started")

	payload, err := json.Marshal(event)
	if err != nil {
		telemetry.RecordSpanError(span, err)
		telemetry.RecordSagaCompensation(ctx, "publish_order_failed", false)
		return fmt.Errorf("failed to marshal order failed event: %w", err)
	}
	if err := a.producer.Publish(ctx, OrderFailedTopic, []byte(event.OrderId), payload); err != nil {
		telemetry.RecordSpanError(span, err)
		telemetry.RecordSagaCompensation(ctx, "publish_order_failed", false)
		return fmt.Errorf("failed to publish order failed event: %w", err)
	}
	telemetry.AddEvent(ctx, "saga.compensation.completed")
	telemetry.RecordSagaCompensation(ctx, "publish_order_failed", true)
	return nil
}

func PlaceOrderWorkflow(ctx workflow.Context, input PlaceOrderWorkflowInput) (result PlaceOrderWorkflowResult, retErr error) {
	activityOptions := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    100 * time.Millisecond,
			BackoffCoefficient: 2,
			MaximumAttempts:    3,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, activityOptions)

	var activities *Activities
	result.OrderId = input.OrderId

	var reservationID, paymentID string
	var inventoryReserved, paymentCharged bool

	defer func() {
		if retErr == nil {
			return
		}

		disconnectedCtx, cancel := workflow.NewDisconnectedContext(ctx)
		defer cancel()
		disconnectedCtx = workflow.WithActivityOptions(disconnectedCtx, activityOptions)

		if paymentCharged {
			_ = workflow.ExecuteActivity(disconnectedCtx, activities.RefundPaymentActivity, RefundPaymentActivityInput{
				PaymentID:   paymentID,
				OrderID:     input.OrderId,
				Amount:      input.Amount,
				TraceParent: input.TraceParent,
			}).Get(disconnectedCtx, nil)
		}
		if inventoryReserved {
			_ = workflow.ExecuteActivity(disconnectedCtx, activities.ReleaseInventoryActivity, ReleaseInventoryActivityInput{
				InventoryID: reservationID,
				OrderID:     input.OrderId,
				ProductID:   input.ProductId,
				Quantity:    input.Quantity,
				Amount:      input.Amount,
				TraceParent: input.TraceParent,
			}).Get(disconnectedCtx, nil)
		}
		_ = workflow.ExecuteActivity(disconnectedCtx, activities.PublishOrderFailedActivity, PublishOrderFailedActivityInput{
			Event: events.OrderCreationFailedEvent{
				OrderId:       input.OrderId,
				FailureReason: retErr.Error(),
			},
			TraceParent: input.TraceParent,
		}).Get(disconnectedCtx, nil)
	}()

	var reserveResult ReserveInventoryActivityResult
	if err := workflow.ExecuteActivity(ctx, activities.ReserveInventoryActivity, ReserveInventoryActivityInput{
		OrderId:     input.OrderId,
		ProductId:   input.ProductId,
		Quantity:    input.Quantity,
		Amount:      input.Amount,
		TraceParent: input.TraceParent,
	}).Get(ctx, &reserveResult); err != nil {
		retErr = fmt.Errorf("failed to reserve inventory: %w", err)
		return result, retErr
	}
	inventoryReserved = true
	reservationID = reserveResult.InventoryId
	result.ReservationId = reservationID

	var chargeResult ChargePaymentActivityResult
	if err := workflow.ExecuteActivity(ctx, activities.ChargePaymentActivity, ChargePaymentActivityInput{
		OrderId:     input.OrderId,
		Amount:      input.Amount,
		TraceParent: input.TraceParent,
	}).Get(ctx, &chargeResult); err != nil {
		retErr = fmt.Errorf("failed to process payment: %w", err)
		return result, retErr
	}
	paymentCharged = true
	paymentID = chargeResult.PaymentId
	result.TransactionId = paymentID

	result.Status = string(models.OrderStatusCreated)

	createdEvent := events.OrderCreatedEvent{
		OrderId:       input.OrderId,
		ProductId:     input.ProductId,
		Quantity:      int32(input.Quantity),
		Amount:        int32(input.Amount),
		Status:        result.Status,
		ReservationId: result.ReservationId,
		TransactionId: result.TransactionId,
	}
	if err := workflow.ExecuteActivity(ctx, activities.PublishOrderCreatedActivity, PublishOrderCreatedActivityInput{
		Event:       createdEvent,
		TraceParent: input.TraceParent,
	}).Get(ctx, nil); err != nil {
		retErr = fmt.Errorf("failed to publish order created event: %w", err)
		return result, retErr
	}

	return result, nil
}
