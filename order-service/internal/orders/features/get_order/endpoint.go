package getorder

import (
	"errors"
	"net/http"
	"order-service/internal/orders/contracts/params"
	"order-service/internal/orders/features/get_order/dtos"
	"order-service/internal/orders/features/get_order/query"

	"order-service/pkg/httperrors"

	"github.com/gin-gonic/gin"
	"github.com/mehdihadeli/go-mediatr"
)

type GetOrderEndpoint struct {
	params.OrderRouteParams
}

func NewGetOrderEndpoint(params params.OrderRouteParams) *GetOrderEndpoint {
	return &GetOrderEndpoint{
		OrderRouteParams: params,
	}
}

func (e *GetOrderEndpoint) MapEndpoint() {
	e.OrderGroup.GET("/:order_id", e.handler())
}

func (e *GetOrderEndpoint) handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("order_id")
		if id == "" {
			e := httperrors.NewHttpError(httperrors.ErrorInvalidRequest, 400)
			c.JSON(e.Code, e)
			return
		}
		q := query.NewGetOrderQuery(id)
		result, err := mediatr.Send[*query.GetOrderQuery, *dtos.GetOrderResponse](c.Request.Context(), q)
		if err != nil {
			var httpErr *httperrors.HttpError
			if errors.As(err, &httpErr) {
				c.JSON(httpErr.Code, httpErr)
				return
			}
			e := httperrors.NewHttpError(err.Error(), http.StatusInternalServerError)
			c.JSON(e.Code, e)
			return
		}
		c.JSON(200, result)
	}
}
