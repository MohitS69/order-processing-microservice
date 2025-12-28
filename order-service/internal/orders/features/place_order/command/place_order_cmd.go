package command

type PlaceOrderCommand struct {
	ProductId string
	Quantity  int
	Amount    int
}

func NewPlaceOrderCommand(productId string, quantity int, amount int) *PlaceOrderCommand {
	return &PlaceOrderCommand{
		ProductId: productId,
		Quantity:  quantity,
		Amount:    amount,
	}
}
