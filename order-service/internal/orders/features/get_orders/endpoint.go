package getorders

import (
	"order-service/internal/orders/contracts/params"
	"order-service/internal/orders/features/get_orders/dtos"
	"order-service/internal/orders/features/get_orders/query"

	"order-service/pkg/httperrors"

	"github.com/gin-gonic/gin"
	"github.com/mehdihadeli/go-mediatr"
)

type GetOrdersEndpoint struct {
	*params.OrderRouteParams
}

func NewGetOrdersEndpoint(params *params.OrderRouteParams) *GetOrdersEndpoint {
	return &GetOrdersEndpoint{
		OrderRouteParams: params,
	}
}

func (e *GetOrdersEndpoint) MapEndpoint() {
	e.OrderGroup.GET("", e.handler())
}

func (e *GetOrdersEndpoint) handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		q := query.NewGetOrdersQuery()
		result, err := mediatr.Send[*query.GetOrdersQuery, *dtos.GetOrdersResponse](c.Request.Context(), q)
		if err != nil {
			e := httperrors.NewHttpError(httperrors.ErrorInternal, 500)
			c.JSON(e.Code, e)
			return
		}
		c.JSON(200, result)
	}
}
