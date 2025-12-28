package query

import (
	"context"
	"order-service/internal/orders/features/get_order/dtos"
	"order-service/internal/orders/repos"
	"order-service/pkg/httperrors"
)

type GetOrderHandler struct {
	repo repos.OrderRepository
}

func NewGetOrderHandler(repo repos.OrderRepository) *GetOrderHandler {
	return &GetOrderHandler{
		repo: repo,
	}
}

func (h *GetOrderHandler) Handle(ctx context.Context, query *GetOrderQuery) (*dtos.GetOrderResponse, error) {
	order, err := h.repo.FindByID(ctx, query.ID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, httperrors.NewHttpError(httperrors.ErrorNotFound, 404)
	}

	return &dtos.GetOrderResponse{
		Order: *order,
	}, nil
}
