package config

import (
	"github.com/samber/do/v2"
	"go.uber.org/zap"
)

func MustSetupLogger(i do.Injector) *zap.Logger {
	config := do.MustInvoke[*Config](i)
	logger := zap.Must(zap.NewProduction())
	if config.ENV == "development" {
		logger = zap.Must(zap.NewDevelopment())
	}
	return logger
}
