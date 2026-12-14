package configurations

import (
	getorderquery "order-service/internal/orders/features/get_order/query"
	getordersquery "order-service/internal/orders/features/get_orders/query"
	"order-service/internal/orders/features/place_order/command"

	"github.com/mehdihadeli/go-mediatr"
)

// ConfigureOrdersMediator registers all query and command handlers with the mediator
func ConfigureOrdersMediator(
	getOrderHandler *getorderquery.GetOrderHandler,
	getOrdersHandler *getordersquery.GetOrdersHandler,
	paceOrderHandler *command.PlaceOrderHandler,
) error {
	// Register GetOrder query handler
	err := mediatr.RegisterRequestHandler(
		getOrderHandler,
	)
	if err != nil {
		return err
	}

	// Register GetOrders query handler
	err = mediatr.RegisterRequestHandler(
		getOrdersHandler,
	)
	if err != nil {
		return err
	}
	err = mediatr.RegisterRequestHandler(
		paceOrderHandler,
	)
	if err != nil {
		return err
	}

	return nil
}
