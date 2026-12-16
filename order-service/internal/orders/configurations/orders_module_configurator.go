package configurations

import (
	"log/slog"
	getorderquery "order-service/internal/orders/features/get_order/query"
	getordersquery "order-service/internal/orders/features/get_orders/query"
	place_order "order-service/internal/orders/features/place_order/command"
	"order-service/pkg/core/web"
)

func ConfigureOrdersModule(
	logger *slog.Logger,
	getOrderHandler *getorderquery.GetOrderHandler,
	getOrdersHandler *getordersquery.GetOrdersHandler,
	placeOrderHandler *place_order.PlaceOrderHandler,
) error {
	err := ConfigureOrdersMediator(
		getOrderHandler,
		getOrdersHandler,
		placeOrderHandler,
	)
	if err != nil {
		logger.Error("Failed to configure orders mediator", "error", err)
		return err
	}

	logger.Info("Orders module configured successfully")
	return nil
}

func MapOrdersEndpoints(endpoints []web.Endpoint) {
	for _, endpoint := range endpoints {
		endpoint.MapEndpoint()
	}
}
