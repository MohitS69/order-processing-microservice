package config

import "time"

func TestConfig() *Config {
	return &Config{
		SerivceName: "test-service",
		Version:     "test",
		HTTPPort:    8080,
		ENV:         "test",
		DB: DatabaseConfig{
			MongoURI:      "mongodb://localhost:27017",
			MongoDatabase: "test-db",
		},
		TOKEN: Token{
			AccessTokenSecret:  []byte("access-secret-123"), // 17 chars
			RefreshTokenSecret: "refresh-secret-1234",       // 19 chars
			AccessTokenExpiry:  time.Minute,
			RefreshTokenExpiry: time.Hour,
		},
		OTel: OTelConfig{
			Enabled:              true,
			ServiceName:          "auth-service",
			ServiceVersion:       "test",
			Environment:          "test",
			ExporterOTLPEndpoint: "http://localhost:14318",
			ExporterOTLPProtocol: "http/protobuf",
			ExporterOTLPInsecure: true,
		},
	}
}
