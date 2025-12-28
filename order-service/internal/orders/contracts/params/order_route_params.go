package params

import (
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

type OrderRouteParams struct {
	fx.In

	Logger     *zap.Logger
	Validator  *validator.Validate
	OrderGroup *gin.RouterGroup
}
