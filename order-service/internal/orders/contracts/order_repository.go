package contract

import (
	"context"
	"order-service/internal/orders/models"
)

type OrderRepository interface {
	FindAll(ctx context.Context, order *models.Order) ([]models.Order, error)
	FindOne(ctx context.Context, order *models.Order) (models.Order, error)
	PlaceOrder(ctx context.Context, order *models.Order) error
}
