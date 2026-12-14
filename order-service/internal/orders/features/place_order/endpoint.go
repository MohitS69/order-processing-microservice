package place_order

import (
	"net/http"
	"order-service/internal/orders/contracts/params"
	"order-service/internal/orders/features/place_order/command"
	"order-service/internal/orders/features/place_order/dtos"
	"order-service/pkg/httperrors"

	"github.com/gin-gonic/gin"
	"github.com/mehdihadeli/go-mediatr"
)

type PlaceOrderEndpoint struct {
	params.OrderRouteParams
}

func NewPlaceOrderEndpoint(params params.OrderRouteParams) *PlaceOrderEndpoint {
	return &PlaceOrderEndpoint{
		OrderRouteParams: params,
	}
}

func (e *PlaceOrderEndpoint) MapEndpoint() {
	e.OrderGroup.POST("/", e.handler())
}
func (e *PlaceOrderEndpoint) handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var dto dtos.PlaceOrderDto
		if err := c.ShouldBindJSON(&dto); err != nil {
			e := httperrors.NewHttpError(httperrors.ErrorInvalidRequest, http.StatusBadRequest)
			c.JSON(e.Code, e)
			return
		}
		cmd := command.NewPlaceOrderCommand(dto.ProductId, dto.Quantity, dto.Amount)
		response, err := mediatr.Send[*command.PlaceOrderCommand, *dtos.PlaceOrderCommandResponse](c.Request.Context(), cmd)
		if err != nil {
			e := httperrors.NewHttpError(httperrors.ErrorInternal, http.StatusInternalServerError)
			c.JSON(e.Code, e)
			return
		}
		c.JSON(http.StatusOK, response)
	}
}
