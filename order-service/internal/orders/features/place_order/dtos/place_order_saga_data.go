package dtos

type PlaceOrderSagaData struct {
	OrderId   string
	ProductId string
	Quantity  int
	Amount    int
	Status    string
}
