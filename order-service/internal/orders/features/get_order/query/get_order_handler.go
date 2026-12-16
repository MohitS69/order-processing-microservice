package query

import (
	"context"
	contract "order-service/internal/orders/contracts"
	"order-service/internal/orders/features/get_order/dtos"
	"order-service/internal/orders/models"
	"order-service/pkg/httperrors"
	"shared/telemetry"

	"go.opentelemetry.io/otel/attribute"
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
	ctx, span := telemetry.StartInternalSpan(ctx, "Get Order Query",
		attribute.String("db.system", "in-memory"),
		attribute.String("db.operation.name", "find_one"),
		attribute.String("order.id", query.ID),
	)
	defer span.End()

	order, err := h.repo.FindOne(ctx, &models.Order{ID: query.ID})
	if err != nil {
		telemetry.RecordSpanError(span, err)
		return nil, err
	}
	if order.ID == "" {
		err := httperrors.NewHttpError(httperrors.ErrorNotFound, 404)
		telemetry.RecordSpanError(span, err)
		return nil, err
	}

	return &dtos.GetOrderResponse{
		Order: order,
	}, nil
}
