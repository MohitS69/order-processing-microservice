package config

import "log/slog"

func MustSetupLogger(config *Config) *slog.Logger {
	return slog.Default()
}
