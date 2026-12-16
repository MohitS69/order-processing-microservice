package place_order

import (
	"context"
	"fmt"

	"order-service/internal/orders/features/place_order/dtos"
	"order-service/internal/shared/sec"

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

	input := PlaceOrderWorkflowInput{
		OrderId:   data.OrderId,
		ProductId: data.ProductId,
		Quantity:  data.Quantity,
		Amount:    data.Amount,
	}

	options := client.StartWorkflowOptions{
		ID:        "place-order-" + id,
		TaskQueue: o.taskQueue,
	}

	run, err := o.client.ExecuteWorkflow(ctx, options, PlaceOrderWorkflow, input)
	if err != nil {
		return fmt.Errorf("failed to start place order workflow: %w", err)
	}

	var result PlaceOrderWorkflowResult
	if err := run.Get(ctx, &result); err != nil {
		return err
	}

	data.Status = result.Status
	data.ReservationId = result.ReservationId
	data.TransactionId = result.TransactionId
	return nil
}

func (o *TemporalOrchestrator) HandleReply(ctx context.Context, reply sec.Reply) error {
	return nil
}
