package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMustLoad(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "config"), 0o755); err != nil {
		t.Fatal(err)
	}

	cfgYAML := `service_name: "payment-service"
version: "1.0.0"
grpc_port: 6000
env: "development"
otel:
    enabled: true
    service_name: "payment-service"
    exporter_otlp_endpoint: "http://localhost:14318"
    exporter_otlp_timeout: "10s"
jitter:
    enabled: true
    min: "5ms"
    max: "40ms"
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
	if cfg.ServiceName != "payment-service" {
		t.Errorf("got service name: %q, want: %q", cfg.ServiceName, "payment-service")
	}
	if cfg.GRPCPort != 6000 {
		t.Errorf("got grpc port: %d, want: %d", cfg.GRPCPort, 6000)
	}
	if !cfg.Jitter.Enabled {
		t.Error("expected jitter to be enabled")
	}
	if cfg.Jitter.Min != 5*time.Millisecond {
		t.Errorf("got jitter min: %v, want: %v", cfg.Jitter.Min, 5*time.Millisecond)
	}
	if cfg.Jitter.Max != 40*time.Millisecond {
		t.Errorf("got jitter max: %v, want: %v", cfg.Jitter.Max, 40*time.Millisecond)
	}
	if !cfg.OTel.Enabled || cfg.OTel.ServiceName != "payment-service" {
		t.Errorf("unexpected otel config: %+v", cfg.OTel)
	}
	if cfg.OTel.ExporterOTLPTimeout != 10*time.Second {
		t.Errorf("got otlp timeout: %v, want: 10s", cfg.OTel.ExporterOTLPTimeout)
	}
}
