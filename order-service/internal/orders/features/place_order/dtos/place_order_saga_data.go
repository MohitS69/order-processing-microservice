package dtos

type PlaceOrderSagaData struct {
	OrderId   string
	ProductId string
	Quantity  int
	Amount    int
	Status    string

	// Saga state tracking
	ReservationId string // From inventory service
	TransactionId string // From payment service
	FailureReason string // For compensation events
}
