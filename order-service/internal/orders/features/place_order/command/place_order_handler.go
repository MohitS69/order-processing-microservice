package command

import (
	"context"
	contract "order-service/internal/orders/contracts"
	"order-service/internal/orders/features/place_order/dtos"
	"order-service/internal/shared/sec"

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

	data := &dtos.PlaceOrderSagaData{
		OrderId:   orderId,
		ProductId: cmd.ProductId,
		Quantity:  cmd.Quantity,
		Amount:    cmd.Amount,
	}

	err := h.orchestrator.Start(ctx, orderId, data)
	if err != nil {
		return nil, err
	}

	return &dtos.PlaceOrderCommandResponse{
		OrderId: orderId,
	}, nil
}
