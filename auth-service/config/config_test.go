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
	if err := os.MkdirAll(filepath.Join(dir, "certs"), 0o755); err != nil {
		t.Fatal(err)
	}

	cfgYAML := `service_name: "auth-service"
version: "1.0.0"
http_port: 3002
env: "development"
db:
    mongo_uri: "mongodb://localhost:27017"
    mongo_database: "auth_service"
tokens:
    refresh_token_expiry: "15m"
    access_token_expiry: "12h"
    refresh_token_secret: "ab"
otel:
    enabled: true
    service_name: "auth-service"
    exporter_otlp_endpoint: "http://localhost:14318"
    exporter_otlp_timeout: "10s"
`
	if err := os.WriteFile(filepath.Join(dir, "config", "config.yaml"), []byte(cfgYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "certs", "private.pem"), []byte("test-private-key"), 0o644); err != nil {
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
	if cfg.SerivceName != "auth-service" {
		t.Errorf("got service name: %q, want: %q", cfg.SerivceName, "auth-service")
	}
	if cfg.HTTPPort != 3002 {
		t.Errorf("got http port: %d, want: %d", cfg.HTTPPort, 3002)
	}
	if cfg.DB.MongoDatabase != "auth_service" {
		t.Errorf("got database: %q, want: %q", cfg.DB.MongoDatabase, "auth_service")
	}
	if cfg.TOKEN.RefreshTokenExpiry.String() != "15m0s" {
		t.Errorf("got refresh expiry: %v, want: 15m", cfg.TOKEN.RefreshTokenExpiry)
	}
	if string(cfg.TOKEN.AccessTokenSecret) != "test-private-key" {
		t.Errorf("got access token secret: %q, want: %q", string(cfg.TOKEN.AccessTokenSecret), "test-private-key")
	}
	if !cfg.OTel.Enabled || cfg.OTel.ServiceName != "auth-service" {
		t.Errorf("unexpected otel config: %+v", cfg.OTel)
	}
	if cfg.OTel.ExporterOTLPTimeout.String() != "10s" {
		t.Errorf("got otlp timeout: %v, want: 10s", cfg.OTel.ExporterOTLPTimeout)
	}
}
