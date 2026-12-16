package config

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"sync"
	"time"
)

var testPrivateKeyPEM = sync.OnceValue(func() []byte {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	return pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	})
})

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
			AccessTokenSecret:  testPrivateKeyPEM(),
			RefreshTokenSecret: "refresh-secret-1234",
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
