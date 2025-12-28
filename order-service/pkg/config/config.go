package config

import (
	"log"
	"os"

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
type GRPCConfig struct {
	PaymentService   string `mapstructure:"payment_service"`
	InventoryService string `mapstructure:"inventory_service"`
}

func MustLoad() *Config {
	var config Config

	v := viper.New()
	v.SetConfigName("config") // config.yaml
	v.SetConfigType("yaml")
	v.AddConfigPath(".")        // project root
	v.AddConfigPath("./config") // optional fallback

	cwd, _ := os.Getwd()
	log.Println("CWD:", cwd)

	if err := v.ReadInConfig(); err != nil {
		log.Fatalf("Error while reading the config: %v", err)
	}

	if err := v.Unmarshal(&config); err != nil {
		log.Fatalf("Error while unmarshalling: %v", err)
	}

	return &config
}
