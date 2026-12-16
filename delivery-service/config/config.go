package config

import (
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	ServiceName string      `mapstructure:"service_name"`
	Version     string      `mapstructure:"version"`
	HTTPPort    int         `mapstructure:"http_port"`
	ENV         string      `mapstructure:"env"`
	Kafka       KafkaConfig `mapstructure:"kafka"`
	OTel        OTelConfig  `mapstructure:"otel"`
}

type KafkaConfig struct {
	Brokers           []string `mapstructure:"brokers"`
	OrderCreatedTopic string   `mapstructure:"order_created_topic"`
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
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	v.BindEnv("kafka.brokers", "KAFKA_BROKERS")

	if err := v.ReadInConfig(); err != nil {
		slog.Error("Error while reading the config", "error", err)
		os.Exit(1)
	}

	if err := v.Unmarshal(&config); err != nil {
		slog.Error("Error while unmarshalling config", "error", err)
		os.Exit(1)
	}

	if len(config.Kafka.Brokers) == 1 && strings.Contains(config.Kafka.Brokers[0], ",") {
		parts := strings.Split(config.Kafka.Brokers[0], ",")
		config.Kafka.Brokers = make([]string, 0, len(parts))
		for _, part := range parts {
			if broker := strings.TrimSpace(part); broker != "" {
				config.Kafka.Brokers = append(config.Kafka.Brokers, broker)
			}
		}
	}
	if config.Kafka.OrderCreatedTopic == "" {
		config.Kafka.OrderCreatedTopic = "order.created"
	}

	return &config
}
