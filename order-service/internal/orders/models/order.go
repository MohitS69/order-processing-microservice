package models

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "PENDING"
	OrderStatusCompleted OrderStatus = "COMPLETED"
	OrderStatusFailed    OrderStatus = "FAILED"
	OrderStatusCreated   OrderStatus = "CREATED"
	OrderStatusRejected  OrderStatus = "REJECTED"
)

type Order struct {
	ID        string      `json:"id"`
	ProductID string      `json:"product_id"`
	Quantity  int32       `json:"quantity"`
	Amount    float64     `json:"amount"`
	Status    OrderStatus `json:"status"`
}
