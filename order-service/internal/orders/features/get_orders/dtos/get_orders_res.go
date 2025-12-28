package dtos

import "order-service/internal/orders/models"

type GetOrdersResponse struct {
	Orders []*models.Order `json:"orders"`
}
