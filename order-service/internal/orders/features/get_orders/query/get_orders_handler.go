package query

import (
	"context"
	"order-service/internal/orders/features/get_orders/dtos"
	"order-service/internal/orders/repos"
)

type GetOrdersHandler struct {
	repo repos.OrderRepository
}

func NewGetOrdersHandler(repo repos.OrderRepository) *GetOrdersHandler {
	return &GetOrdersHandler{
		repo: repo,
	}
}

func (h *GetOrdersHandler) Handle(ctx context.Context, query *GetOrdersQuery) (*dtos.GetOrdersResponse, error) {
	orders, err := h.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	return &dtos.GetOrdersResponse{
		Orders: orders,
	}, nil
}
