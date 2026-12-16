package config

import (
	"log/slog"

	"github.com/samber/do/v2"
)

func MustSetupLogger(i do.Injector) *slog.Logger {
	_ = do.MustInvoke[*Config](i)
	return slog.Default()
}
