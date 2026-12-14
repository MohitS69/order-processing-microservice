package query

import (
	"context"
	contract "order-service/internal/orders/contracts"
	"order-service/internal/orders/features/get_order/dtos"
	"order-service/internal/orders/models"
	"order-service/pkg/httperrors"
)

type GetOrderHandler struct {
	repo contract.OrderRepository
}

func NewGetOrderHandler(repo contract.OrderRepository) *GetOrderHandler {
	return &GetOrderHandler{
		repo: repo,
	}
}

func (h *GetOrderHandler) Handle(ctx context.Context, query *GetOrderQuery) (*dtos.GetOrderResponse, error) {
	order, err := h.repo.FindOne(ctx, &models.Order{ID: query.ID})
	if err != nil {
		return nil, err
	}
	if order.ID == "" {
		return nil, httperrors.NewHttpError(httperrors.ErrorNotFound, 404)
	}

	return &dtos.GetOrderResponse{
		Order: order,
	}, nil
}
