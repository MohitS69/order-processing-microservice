package dtos

type PlaceOrderDto struct {
	ProductId string `json:"product_id"`
	Quantity  int    `json:"quantity"`
	Amount    int    `json:"amount"`
}
