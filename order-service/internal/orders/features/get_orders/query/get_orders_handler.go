package query

import (
	"context"
	contract "order-service/internal/orders/contracts"
	"order-service/internal/orders/features/get_orders/dtos"
	"order-service/internal/orders/models"
)

type GetOrdersHandler struct {
	repo contract.OrderRepository
}

func NewGetOrdersHandler(repo contract.OrderRepository) *GetOrdersHandler {
	return &GetOrdersHandler{
		repo: repo,
	}
}

func (h *GetOrdersHandler) Handle(ctx context.Context, query *GetOrdersQuery) (*dtos.GetOrdersResponse, error) {
	orders, err := h.repo.FindAll(ctx, &models.Order{})
	if err != nil {
		return nil, err
	}

	// Convert []models.Order to []*models.Order for the response DTO
	result := make([]*models.Order, len(orders))
	for i := range orders {
		result[i] = &orders[i]
	}

	return &dtos.GetOrdersResponse{
		Orders: result,
	}, nil
}
