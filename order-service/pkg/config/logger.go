package config

import (
	"go.uber.org/zap"
)

func MustSetupLogger(config *Config) *zap.Logger {
	logger := zap.Must(zap.NewProduction())
	if config.ENV == "development" {
		logger = zap.Must(zap.NewDevelopment())
	}
	return logger
}
