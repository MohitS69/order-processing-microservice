package config

import (
	"log/slog"
	"os"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	SerivceName string         `mapstructure:"service_name"`
	Version     string         `mapstructure:"version"`
	HTTPPort    int            `mapstructure:"http_port"`
	ENV         string         `mapstructure:"env"`
	DB          DatabaseConfig `mapstructure:"db"`
	TOKEN       Token          `mapstructure:"tokens"`
	OTel        OTelConfig     `mapstructure:"otel"`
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

type DatabaseConfig struct {
	MongoURI                    string `mapstructure:"mongo_uri"`
	MongoDatabase               string `mapstructure:"mongo_database"`
	MongoTimeout                int    `mapstructure:"mongo_timeout"`
	MongoMaxPoolSize            int    `mapstructure:"mongo_max_pool_size"`
	MongoMinPoolSize            int    `mapstructure:"mongo_min_pool_size"`
	MongoMaxConnIdleTime        int    `mapstructure:"mongo_max_conn_idle_time"`
	MongoServerSelectionTimeout int    `mapstructure:"mongo_server_selection_timeout"`
	MongoRetryWrites            bool   `mapstructure:"mongo_retry_writes"`
	MongoRetryReads             bool   `mapstructure:"mongo_retry_reads"`
	MongoUserCollectionName     string `mapstructure:"mongo_user_collection_name"`
	MongoTokenCollectionName    string `mapstructure:"mongo_token_collection_name"`
}
type Token struct {
	RefreshTokenSecret string        `mapstructure:"refresh_token_secret"`
	AccessTokenSecret  []byte        `mapstructure:"-"`
	RefreshTokenExpiry time.Duration `mapstructure:"refresh_token_expiry"`
	AccessTokenExpiry  time.Duration `mapstructure:"access_token_expiry"`
}

func MustLoad() *Config {
	var config Config

	v := viper.New()
	v.SetConfigName("config") // config.yaml
	v.SetConfigType("yaml")
	v.AddConfigPath(".")        // project root
	v.AddConfigPath("./config") // optional fallback

	cwd, _ := os.Getwd()
	slog.Debug("Working directory", "cwd", cwd)

	if err := v.ReadInConfig(); err != nil {
		slog.Error("Error while reading the config", "error", err)
		os.Exit(1)
	}

	if err := v.Unmarshal(&config); err != nil {
		slog.Error("Error while unmarshalling config", "error", err)
		os.Exit(1)
	}

	privateKey, err := os.ReadFile("certs/private.pem")
	if err != nil {
		slog.Error("Failed to read private key", "error", err)
		os.Exit(1)
	}
	config.TOKEN.AccessTokenSecret = privateKey

	return &config
}
