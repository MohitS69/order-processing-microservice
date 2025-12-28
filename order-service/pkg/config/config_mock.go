package config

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
	}
}
