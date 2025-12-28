package query

type GetOrdersQuery struct {
	// Add pagination or filtering fields if needed
	// For now, this will return all orders
}

func NewGetOrdersQuery() *GetOrdersQuery {
	return &GetOrdersQuery{}
}
