package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMustLoad(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "config"), 0o755); err != nil {
		t.Fatal(err)
	}

	cfgYAML := `service_name: "delivery-service"
version: "1.0.0"
http_port: 8084
env: "development"
kafka:
    brokers:
        - "localhost:9092"
otel:
    enabled: true
    service_name: "delivery-service"
    exporter_otlp_endpoint: "http://localhost:14318"
    exporter_otlp_timeout: "10s"
`
	if err := os.WriteFile(filepath.Join(dir, "config", "config.yaml"), []byte(cfgYAML), 0o644); err != nil {
		t.Fatal(err)
	}

	originalWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Chdir(originalWD); err != nil {
			t.Fatal(err)
		}
	}()

	cfg := MustLoad()
	if cfg.ServiceName != "delivery-service" {
		t.Errorf("got service name: %q, want: %q", cfg.ServiceName, "delivery-service")
	}
	if cfg.HTTPPort != 8084 {
		t.Errorf("got http port: %d, want: %d", cfg.HTTPPort, 8084)
	}
	if len(cfg.Kafka.Brokers) != 1 || cfg.Kafka.Brokers[0] != "localhost:9092" {
		t.Errorf("got kafka brokers: %v, want [localhost:9092]", cfg.Kafka.Brokers)
	}
	if !cfg.OTel.Enabled || cfg.OTel.ServiceName != "delivery-service" {
		t.Errorf("unexpected otel config: %+v", cfg.OTel)
	}
	if cfg.OTel.ExporterOTLPTimeout.String() != "10s" {
		t.Errorf("got otlp timeout: %v, want 10s", cfg.OTel.ExporterOTLPTimeout)
	}
}
