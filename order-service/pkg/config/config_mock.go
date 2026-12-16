package config

import "time"

func TestConfig() *Config {
	return &Config{
		SerivceName: "test-service",
		Version:     "test",
		HTTPPort:    8080,
		ENV:         "test",
		DB: DatabaseConfig{
			PGURI:                   "mongodb://localhost:27017",
			PGMaxConnections:        "100",
			PGMinConnections:        "10",
			PGMaxIdleConnections:    "10",
			PGMaxConnectionLifetime: "10",
			PGDatabase:              "test-db",
		},
		OTel: OTelConfig{
			Enabled:              true,
			ServiceName:          "order-service",
			ServiceVersion:       "test",
			Environment:          "test",
			ExporterOTLPEndpoint: "http://localhost:14318",
			ExporterOTLPProtocol: "http/protobuf",
			ExporterOTLPInsecure: true,
		},
		Resilience: ResilienceConfig{
			Timeout:                2 * time.Second,
			MaxConcurrentRequests:  100,
			RequestVolumeThreshold: 20,
			SleepWindow:            5 * time.Second,
			ErrorPercentThreshold:  50,
			RetryMaxAttempts:       3,
			RetryInitialBackoff:    100 * time.Millisecond,
			RetryMaxBackoff:        time.Second,
			RetryBackoffMultiplier: 2.0,
			RetryJitterFraction:    0.2,
		},
		Workflow: WorkflowConfig{
			Engine: WorkflowEngineSaga,
		},
		Temporal: TemporalConfig{
			Address:   "localhost:7233",
			Namespace: "default",
			TaskQueue: "order-service",
		},
		Auth: AuthConfig{
			JWKSURL:  "http://localhost:3002/.well-known/jwks.json",
			Issuer:   "auth-service",
			CacheTTL: 5 * time.Minute,
			Timeout:  3 * time.Second,
		},
	}
}
