package configurations

import (
	getorderquery "order-service/internal/orders/features/get_order/query"
	getordersquery "order-service/internal/orders/features/get_orders/query"
	place_order "order-service/internal/orders/features/place_order/command"
	"order-service/pkg/core/web"

	"go.uber.org/zap"
)

// ConfigureOrdersModule sets up mediator and mappings
func ConfigureOrdersModule(
	logger *zap.Logger,
	getOrderHandler *getorderquery.GetOrderHandler,
	getOrdersHandler *getordersquery.GetOrdersHandler,
	placeOrderHandler *place_order.PlaceOrderHandler,
) error {
	// Configure mediator
	err := ConfigureOrdersMediator(
		getOrderHandler,
		getOrdersHandler,
		placeOrderHandler,
	)
	if err != nil {
		logger.Error("Failed to configure orders mediator", zap.Error(err))
		return err
	}

	logger.Info("Orders module configured successfully")
	return nil
}

// MapOrdersEndpoints maps all order endpoints to the router
func MapOrdersEndpoints(endpoints []web.Endpoint) {
	for _, endpoint := range endpoints {
		endpoint.MapEndpoint()
	}
}
