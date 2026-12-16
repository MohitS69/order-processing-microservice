package params

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/fx"
)

type OrderRouteParams struct {
	fx.In

	Logger     *slog.Logger
	Validator  *validator.Validate
	OrderGroup *gin.RouterGroup
}
