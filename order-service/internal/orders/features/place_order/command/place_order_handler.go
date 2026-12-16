package command

import (
	"context"
	contract "order-service/internal/orders/contracts"
	"order-service/internal/orders/features/place_order/dtos"
	"order-service/internal/orders/models"
	"order-service/internal/shared/sec"
	"shared/telemetry"
	"time"

	"github.com/google/uuid"
)

type PlaceOrderHandler struct {
	repo         contract.OrderRepository
	orchestrator sec.Orchestrator[*dtos.PlaceOrderSagaData]
}

func NewPlaceOrderHandler(
	repo contract.OrderRepository,
	orchestrator sec.Orchestrator[*dtos.PlaceOrderSagaData],
) *PlaceOrderHandler {
	return &PlaceOrderHandler{
		repo:         repo,
		orchestrator: orchestrator,
	}
}

func (h *PlaceOrderHandler) Handle(ctx context.Context, cmd *PlaceOrderCommand) (*dtos.PlaceOrderCommandResponse, error) {
	orderId := uuid.New().String()
	ctx = telemetry.WithOrderContext(ctx, orderId, cmd.ProductId, cmd.Quantity, cmd.Amount)

	data := &dtos.PlaceOrderSagaData{
		OrderId:   orderId,
		ProductId: cmd.ProductId,
		Quantity:  cmd.Quantity,
		Amount:    cmd.Amount,
	}

	start := time.Now()
	telemetry.SagaStarted(ctx)
	defer telemetry.SagaFinished(ctx)

	err := h.orchestrator.Start(ctx, orderId, data)
	telemetry.RecordSagaDuration(ctx, time.Since(start))
	if err != nil {
		telemetry.RecordOrderFailed(ctx)
		return nil, err
	}

	order := &models.Order{
		ID:        orderId,
		ProductID: cmd.ProductId,
		Quantity:  int32(cmd.Quantity),
		Amount:    float64(cmd.Amount),
		Status:    models.OrderStatusCreated,
	}
	if err := h.repo.PlaceOrder(ctx, order); err != nil {
		telemetry.RecordOrderFailed(ctx)
		return nil, err
	}
	telemetry.RecordOrderCreated(ctx)

	return &dtos.PlaceOrderCommandResponse{
		OrderId: orderId,
	}, nil
}
