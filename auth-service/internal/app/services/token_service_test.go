package services

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"strings"
	"testing"

	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwt"
)

func generateTestPrivateKeyPEM(t *testing.T) ([]byte, *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	})
	return pemBytes, key
}

func TestJwtTokenService(t *testing.T) {
	keyPEM, _ := generateTestPrivateKeyPEM(t)
	svc, err := NewTokenService("auth-service", keyPEM)
	if err != nil {
		t.Fatalf("NewTokenService returned error: %v", err)
	}

	t.Run("generates and verifies an access token", func(t *testing.T) {
		token, err := svc.GenerateToken("user-123", TokenTypeAccess)
		if err != nil {
			t.Fatalf("GenerateToken returned error: %v", err)
		}
		if token == "" {
			t.Fatal("expected non-empty token")
		}

		sub, err := svc.VerifyToken(token, TokenTypeAccess)
		if err != nil {
			t.Fatalf("VerifyToken returned error: %v", err)
		}
		if sub != "user-123" {
			t.Errorf("got sub: %q, want: %q", sub, "user-123")
		}
	})

	t.Run("rejects token with wrong token type", func(t *testing.T) {
		token, err := svc.GenerateToken("user-123", TokenTypeRefresh)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := svc.VerifyToken(token, TokenTypeAccess); err == nil {
			t.Fatal("expected error when verifying refresh token as access token")
		}
		if _, err := svc.VerifyToken(token, TokenTypeRefresh); err != nil {
			t.Fatalf("expected refresh token to verify: %v", err)
		}
	})

	t.Run("uses RS256 and embeds key id", func(t *testing.T) {
		token, err := svc.GenerateToken("user-123", TokenTypeAccess)
		if err != nil {
			t.Fatal(err)
		}
		tok, err := jwt.Parse([]byte(token), jwt.WithKeySet(svc.jwks), jwt.WithValidate(true))
		if err != nil {
			t.Fatalf("jwt.Parse returned error: %v", err)
		}
		issuer, ok := tok.Issuer()
		if !ok || issuer != "auth-service" {
			t.Errorf("got issuer: %q (ok=%v), want: %q", issuer, ok, "auth-service")
		}
		if _, ok := tok.Expiration(); !ok {
			t.Error("expected token to have an expiration")
		}

		txt, err := svc.JWKSJSON()
		if err != nil {
			t.Fatal(err)
		}
		var jwks map[string]any
		if err := json.Unmarshal(txt, &jwks); err != nil {
			t.Fatal(err)
		}
		keys, ok := jwks["keys"].([]any)
		if !ok || len(keys) != 1 {
			t.Fatalf("expected one JWK, got: %s", txt)
		}
		key := keys[0].(map[string]any)
		if key["kid"] != keyID {
			t.Errorf("got kid: %v, want: %v", key["kid"], keyID)
		}
		if key["alg"] != jwa.RS256().String() {
			t.Errorf("got alg: %v, want: %v", key["alg"], jwa.RS256().String())
		}
	})

	t.Run("rejects token signed with a different key", func(t *testing.T) {
		otherPEM, _ := generateTestPrivateKeyPEM(t)
		otherSvc, err := NewTokenService("auth-service", otherPEM)
		if err != nil {
			t.Fatal(err)
		}
		token, err := otherSvc.GenerateToken("user-123", TokenTypeAccess)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := svc.VerifyToken(token, TokenTypeAccess); err == nil {
			t.Fatal("expected error for token signed with different key")
		}
	})

	t.Run("rejects malformed token", func(t *testing.T) {
		if _, err := svc.VerifyToken("not-a-jwt", TokenTypeAccess); err == nil {
			t.Fatal("expected error for malformed token, got nil")
		}
	})

	t.Run("rejects tampered token", func(t *testing.T) {
		token, err := svc.GenerateToken("user-123", TokenTypeAccess)
		if err != nil {
			t.Fatal(err)
		}
		tampered := token[:strings.LastIndex(token, ".")+1] + "invalid-signature"
		if _, err := svc.VerifyToken(tampered, TokenTypeAccess); err == nil {
			t.Fatal("expected error for tampered token, got nil")
		}
	})

	t.Run("rejects invalid private key", func(t *testing.T) {
		if _, err := NewTokenService("auth-service", []byte("not-a-pem")); err == nil {
			t.Fatal("expected error for invalid private key")
		}
	})
}
