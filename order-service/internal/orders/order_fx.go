package orders

import (
	"order-service/internal/orders/configurations"
	"order-service/internal/orders/contracts/params"
	getorder "order-service/internal/orders/features/get_order"
	getorders "order-service/internal/orders/features/get_orders"
	"order-service/internal/orders/repos"
	"order-service/pkg/core/web"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

var Module = fx.Module(
	"ordersfx",

	// Repository
	fx.Provide(repos.NewInMemoryOrderRepository),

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
	),

	// Route params
	fx.Provide(
		func(logger *zap.Logger, validator *validator.Validate, orderGroup *gin.RouterGroup) *params.OrderRouteParams {
			return &params.OrderRouteParams{
				Logger:     logger,
				Validator:  validator,
				OrderGroup: orderGroup,
			}
		},
	),

	// Router group
	fx.Provide(func(router *gin.Engine) *gin.RouterGroup {
		return router.Group("/")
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
)
