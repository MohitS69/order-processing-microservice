package orders

import (
	"order-service/internal/orders/configurations"
	contract "order-service/internal/orders/contracts"
	getorder "order-service/internal/orders/features/get_order"
	getorderquery "order-service/internal/orders/features/get_order/query"
	getorders "order-service/internal/orders/features/get_orders"
	getordersquery "order-service/internal/orders/features/get_orders/query"
	"order-service/internal/orders/features/place_order"
	place_order_cmd "order-service/internal/orders/features/place_order/command"
	"order-service/internal/orders/repos"
	authpkg "order-service/pkg/auth"
	"order-service/pkg/core/web"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
)

var Module = fx.Module(
	"ordersfx",

	// Repository
	fx.Provide(
		repos.NewInMemoryOrderRepository,
		fx.Annotate(
			func(r *repos.InMemoryOrderRepository) contract.OrderRepository { return r },
			fx.As(new(contract.OrderRepository)),
		),
	),

	// Handlers
	fx.Provide(
		getorderquery.NewGetOrderHandler,
		getordersquery.NewGetOrdersHandler,
		place_order_cmd.NewPlaceOrderHandler,
	),

	// Endpoints
	fx.Provide(
		web.AsRoute(
			getorder.NewGetOrderEndpoint,
			"order-routes",
		),
		web.AsRoute(
			getorders.NewGetOrdersEndpoint,
			"order-routes",
		),
		web.AsRoute(
			place_order.NewPlaceOrderEndpoint,
			"order-routes",
		),
	),

	// Router group
	fx.Provide(func(router *gin.Engine, verifier *authpkg.Verifier) *gin.RouterGroup {
		return router.Group("/", verifier.GinMiddleware())
	}),

	// Invoke mediator configuration
	fx.Invoke(configurations.ConfigureOrdersModule),

	// Invoke endpoint mapping
	fx.Invoke(
		fx.Annotate(
			configurations.MapOrdersEndpoints,
			fx.ParamTags(`group:"order-routes"`),
		),
	),

	// Saga / Temporal Orchestrator
	fx.Provide(
		place_order.NewTemporalRuntime,
		place_order.NewOrchestrator,
	),
)
