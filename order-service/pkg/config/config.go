package config

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

const (
	WorkflowEngineSaga     = "saga"
	WorkflowEngineTemporal = "temporal"
)

type Config struct {
	SerivceName string           `mapstructure:"service_name"`
	Version     string           `mapstructure:"version"`
	HTTPPort    int              `mapstructure:"http_port"`
	ENV         string           `mapstructure:"env"`
	DB          DatabaseConfig   `mapstructure:"db"`
	Kafka       KafkaConfig      `mapstructure:"kafka"`
	GRPC        GRPCConfig       `mapstructure:"grpc"`
	OTel        OTelConfig       `mapstructure:"otel"`
	Resilience  ResilienceConfig `mapstructure:"resilience"`
	Workflow    WorkflowConfig   `mapstructure:"workflow"`
	Temporal    TemporalConfig   `mapstructure:"temporal"`
	Auth        AuthConfig       `mapstructure:"auth"`
}

type AuthConfig struct {
	JWKSURL  string        `mapstructure:"jwks_url"`
	Issuer   string        `mapstructure:"issuer"`
	CacheTTL time.Duration `mapstructure:"cache_ttl"`
	Timeout  time.Duration `mapstructure:"timeout"`
}

type WorkflowConfig struct {
	Engine string `mapstructure:"engine"`
}

type TemporalConfig struct {
	Address   string `mapstructure:"address"`
	Namespace string `mapstructure:"namespace"`
	TaskQueue string `mapstructure:"task_queue"`
}

type ResilienceConfig struct {
	Timeout                time.Duration `mapstructure:"timeout"`
	MaxConcurrentRequests  int           `mapstructure:"max_concurrent_requests"`
	RequestVolumeThreshold int           `mapstructure:"request_volume_threshold"`
	SleepWindow            time.Duration `mapstructure:"sleep_window"`
	ErrorPercentThreshold  int           `mapstructure:"error_percent_threshold"`
	RetryMaxAttempts       int           `mapstructure:"retry_max_attempts"`
	RetryInitialBackoff    time.Duration `mapstructure:"retry_initial_backoff"`
	RetryMaxBackoff        time.Duration `mapstructure:"retry_max_backoff"`
	RetryBackoffMultiplier float64       `mapstructure:"retry_backoff_multiplier"`
	RetryJitterFraction    float64       `mapstructure:"retry_jitter_fraction"`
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
	PGURI                   string `mapstructure:"pg_uri"`
	PGMaxConnections        string `mapstructure:"pg_max_connections"`
	PGMinConnections        string `mapstructure:"pg_min_connections"`
	PGMaxIdleConnections    string `mapstructure:"pg_max_idle_connections"`
	PGMaxConnectionLifetime string `mapstructure:"pg_max_connection_lifetime"`
	PGDatabase              string `mapstructure:"pg_database"`
}
type KafkaConfig struct {
	Brokers []string `mapstructure:"brokers"`
}

// UnmarshalYAML custom unmarshaler to handle comma-separated broker strings
func (k *KafkaConfig) UnmarshalYAML(unmarshal func(interface{}) error) error {
	type rawKafkaConfig struct {
		Brokers interface{} `yaml:"brokers"`
	}

	var raw rawKafkaConfig
	if err := unmarshal(&raw); err != nil {
		return err
	}

	// Handle different broker formats
	switch v := raw.Brokers.(type) {
	case string:
		// Single string - check if comma-separated
		if strings.Contains(v, ",") {
			k.Brokers = strings.Split(v, ",")
			// Trim whitespace from each broker
			for i := range k.Brokers {
				k.Brokers[i] = strings.TrimSpace(k.Brokers[i])
			}
		} else {
			k.Brokers = []string{v}
		}
	case []interface{}:
		// Array of values
		k.Brokers = make([]string, len(v))
		for i, broker := range v {
			if s, ok := broker.(string); ok {
				// Check if this string is comma-separated
				if strings.Contains(s, ",") {
					// Split and flatten
					parts := strings.Split(s, ",")
					for _, part := range parts {
						k.Brokers = append(k.Brokers, strings.TrimSpace(part))
					}
				} else {
					k.Brokers[i] = s
				}
			}
		}
	}

	return nil
}

type GRPCConfig struct {
	PaymentService   string `mapstructure:"payment_service"`
	InventoryService string `mapstructure:"inventory_service"`
}

func MustLoad() *Config {
	var config Config

	// Load .env file
	cwd, _ := os.Getwd()
	slog.Debug("Working directory", "cwd", cwd)

	envPath := filepath.Join(cwd, "..", ".env")
	if err := godotenv.Load(envPath); err != nil {
		slog.Warn("Could not load .env file", "path", envPath, "error", err)
		if err := godotenv.Load(); err != nil {
			slog.Warn("Could not load .env file from current directory", "error", err)
		}
	}

	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./pkg/config")

	// Enable automatic environment variable reading
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))

	if err := v.ReadInConfig(); err != nil {
		slog.Error("Error while reading the config", "error", err)
		os.Exit(1)
	}

	// Manually bind specific env vars to config keys
	v.BindEnv("kafka.brokers", "KAFKA_BROKERS")

	if err := v.Unmarshal(&config); err != nil {
		slog.Error("Error while unmarshalling config", "error", err)
		os.Exit(1)
	}

	// Post-process: Split comma-separated KAFKA_BROKERS if it came as a single string
	if len(config.Kafka.Brokers) == 1 && strings.Contains(config.Kafka.Brokers[0], ",") {
		config.Kafka.Brokers = strings.Split(config.Kafka.Brokers[0], ",")
		for i := range config.Kafka.Brokers {
			config.Kafka.Brokers[i] = strings.TrimSpace(config.Kafka.Brokers[i])
		}
	}

	slog.Debug("Loaded Kafka brokers", "brokers", config.Kafka.Brokers)

	return &config
}
