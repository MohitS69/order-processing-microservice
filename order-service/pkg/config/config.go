package config

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	SerivceName string         `mapstructure:"service_name"`
	Version     string         `mapstructure:"version"`
	HTTPPort    int            `mapstructure:"http_port"`
	ENV         string         `mapstructure:"env"`
	DB          DatabaseConfig `mapstructure:"db"`
	Kafka       KafkaConfig    `mapstructure:"kafka"`
	GRPC        GRPCConfig     `mapstructure:"grpc"`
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
	log.Println("CWD:", cwd)

	envPath := filepath.Join(cwd, "..", ".env")
	if err := godotenv.Load(envPath); err != nil {
		log.Printf("Warning: Could not load .env file from %s: %v", envPath, err)
		if err := godotenv.Load(); err != nil {
			log.Printf("Warning: Could not load .env file from current directory: %v", err)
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
		log.Fatalf("Error while reading the config: %v", err)
	}

	// Manually bind specific env vars to config keys
	v.BindEnv("kafka.brokers", "KAFKA_BROKERS")

	if err := v.Unmarshal(&config); err != nil {
		log.Fatalf("Error while unmarshalling: %v", err)
	}

	// Post-process: Split comma-separated KAFKA_BROKERS if it came as a single string
	if len(config.Kafka.Brokers) == 1 && strings.Contains(config.Kafka.Brokers[0], ",") {
		config.Kafka.Brokers = strings.Split(config.Kafka.Brokers[0], ",")
		for i := range config.Kafka.Brokers {
			config.Kafka.Brokers[i] = strings.TrimSpace(config.Kafka.Brokers[i])
		}
	}

	log.Printf("✓ Loaded Kafka brokers: %v", config.Kafka.Brokers)

	return &config
}
