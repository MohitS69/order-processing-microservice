package events

type OrderCreatedEvent struct {
	OrderId       string `json:"order_id"`
	ProductId     string `json:"product_id"`
	Quantity      int32  `json:"quantity"`
	Amount        int32  `json:"amount"`
	Status        string `json:"status"`
	ReservationId string `json:"reservation_id"`
	TransactionId string `json:"transaction_id"`
}

type OrderCreationFailedEvent struct {
	OrderId       string `json:"order_id"`
	FailureReason string `json:"failure_reason"`
}
