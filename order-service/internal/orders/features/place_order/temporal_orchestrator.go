package place_order

import (
	"context"
	"fmt"

	"order-service/internal/orders/features/place_order/dtos"
	"order-service/internal/shared/sec"
	"shared/telemetry"

	"go.opentelemetry.io/otel/attribute"
	"go.temporal.io/sdk/client"
)

type TemporalOrchestrator struct {
	client    client.Client
	taskQueue string
}

func NewTemporalOrchestrator(temporalClient client.Client, taskQueue string) sec.Orchestrator[*dtos.PlaceOrderSagaData] {
	return &TemporalOrchestrator{
		client:    temporalClient,
		taskQueue: taskQueue,
	}
}

func (o *TemporalOrchestrator) Start(ctx context.Context, id string, data *dtos.PlaceOrderSagaData) error {
	if o.client == nil {
		return fmt.Errorf("temporal client is not configured")
	}

	ctx, span := telemetry.StartInternalSpan(ctx, "Create Order",
		attribute.String("order.id", data.OrderId),
		attribute.String("product.id", data.ProductId),
		attribute.Int("order.quantity", data.Quantity),
		attribute.Int("order.amount", data.Amount),
	)
	defer span.End()

	input := PlaceOrderWorkflowInput{
		OrderId:     data.OrderId,
		ProductId:   data.ProductId,
		Quantity:    data.Quantity,
		Amount:      data.Amount,
		TraceParent: telemetry.TraceParent(ctx),
	}

	options := client.StartWorkflowOptions{
		ID:        "place-order-" + id,
		TaskQueue: o.taskQueue,
	}

	run, err := o.client.ExecuteWorkflow(ctx, options, PlaceOrderWorkflow, input)
	if err != nil {
		telemetry.RecordSpanError(span, err)
		return fmt.Errorf("failed to start place order workflow: %w", err)
	}

	var result PlaceOrderWorkflowResult
	if err := run.Get(ctx, &result); err != nil {
		telemetry.RecordSpanError(span, err)
		return err
	}

	telemetry.AddEvent(ctx, "order.created")
	data.Status = result.Status
	data.ReservationId = result.ReservationId
	data.TransactionId = result.TransactionId
	return nil
}

func (o *TemporalOrchestrator) HandleReply(ctx context.Context, reply sec.Reply) error {
	return nil
}
