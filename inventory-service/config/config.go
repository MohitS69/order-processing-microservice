package config

import (
	"log/slog"
	"os"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	ServiceName string       `mapstructure:"service_name"`
	Version     string       `mapstructure:"version"`
	GRPCPort    int          `mapstructure:"grpc_port"`
	ENV         string       `mapstructure:"env"`
	OTel        OTelConfig   `mapstructure:"otel"`
	Jitter      JitterConfig `mapstructure:"jitter"`
}

type JitterConfig struct {
	Enabled bool          `mapstructure:"enabled"`
	Min     time.Duration `mapstructure:"min"`
	Max     time.Duration `mapstructure:"max"`
}

type OTelConfig struct {
	Enabled                 bool          `mapstructure:"enabled"`
	SDKDisabled             bool          `mapstructure:"sdk_disabled"`
	ServiceName             string        `mapstructure:"service_name"`
	ServiceVersion          string        `mapstructure:"service_version"`
	Environment             string        `mapstructure:"environment"`
	ResourceAttributes      string        `mapstructure:"resource_attributes"`
	ExporterOTLPEndpoint    string        `mapstructure:"exporter_otlp_endpoint"`
	ExporterOTLPProtocol    string        `mapstructure:"exporter_otlp_protocol"`
	ExporterOTLPInsecure    bool          `mapstructure:"exporter_otlp_insecure"`
	ExporterOTLPTimeout     time.Duration `mapstructure:"exporter_otlp_timeout"`
	ExporterOTLPCompression string        `mapstructure:"exporter_otlp_compression"`
	TracesExporter          string        `mapstructure:"traces_exporter"`
	MetricsExporter         string        `mapstructure:"metrics_exporter"`
	LogsExporter            string        `mapstructure:"logs_exporter"`
	TracesSampler           string        `mapstructure:"traces_sampler"`
	TracesSamplerArg        float64       `mapstructure:"traces_sampler_arg"`
	Propagators             string        `mapstructure:"propagators"`
	BSPMaxQueueSize         int           `mapstructure:"bsp_max_queue_size"`
	BSPMaxExportBatchSize   int           `mapstructure:"bsp_max_export_batch_size"`
	BSPExportTimeout        time.Duration `mapstructure:"bsp_export_timeout"`
	BSPScheduleDelay        time.Duration `mapstructure:"bsp_schedule_delay"`
	MetricExportInterval    time.Duration `mapstructure:"metric_export_interval"`
	MetricExportTimeout     time.Duration `mapstructure:"metric_export_timeout"`
}

func MustLoad() *Config {
	var config Config

	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")

	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		slog.Error("Error while reading the config", "error", err)
		os.Exit(1)
	}

	if err := v.Unmarshal(&config); err != nil {
		slog.Error("Error while unmarshalling config", "error", err)
		os.Exit(1)
	}

	return &config
}
