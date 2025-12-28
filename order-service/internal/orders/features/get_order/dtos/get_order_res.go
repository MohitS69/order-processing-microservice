package dtos

import "order-service/internal/orders/models"

type GetOrderResponse struct {
	models.Order
}
