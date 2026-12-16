package query

type GetOrderQuery struct {
	ID string
}

func NewGetOrderQuery(id string) *GetOrderQuery {
	return &GetOrderQuery{
		ID: id,
	}
}
