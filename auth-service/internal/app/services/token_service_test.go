package services

import (
	"strings"
	"testing"

	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwt"
)

func TestJwtTokenService(t *testing.T) {
	secret := []byte("test-secret-key")
	svc := NewTokenService("auth-service")

	t.Run("generates and verifies a token", func(t *testing.T) {
		token, err := svc.GenerateToken("user-123", secret)
		if err != nil {
			t.Fatalf("GenerateToken returned error: %v", err)
		}
		if token == "" {
			t.Fatal("expected non-empty token")
		}

		sub, err := svc.VerifyToken(token, secret)
		if err != nil {
			t.Fatalf("VerifyToken returned error: %v", err)
		}
		if sub != "user-123" {
			t.Errorf("got sub: %q, want: %q", sub, "user-123")
		}
	})

	t.Run("token contains issuer and expiration", func(t *testing.T) {
		token, err := svc.GenerateToken("user-123", secret)
		if err != nil {
			t.Fatalf("GenerateToken returned error: %v", err)
		}

		tok, err := jwt.Parse([]byte(token), jwt.WithKey(jwa.HS256(), secret))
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
	})

	t.Run("rejects token signed with a different secret", func(t *testing.T) {
		token, err := svc.GenerateToken("user-123", secret)
		if err != nil {
			t.Fatalf("GenerateToken returned error: %v", err)
		}

		if _, err := svc.VerifyToken(token, []byte("other-secret-key")); err == nil {
			t.Fatal("expected error for wrong secret, got nil")
		}
	})

	t.Run("rejects malformed token", func(t *testing.T) {
		if _, err := svc.VerifyToken("not-a-jwt", secret); err == nil {
			t.Fatal("expected error for malformed token, got nil")
		}
	})

	t.Run("rejects tampered token", func(t *testing.T) {
		token, err := svc.GenerateToken("user-123", secret)
		if err != nil {
			t.Fatalf("GenerateToken returned error: %v", err)
		}

		tampered := token[:strings.LastIndex(token, ".")+1] + "invalid-signature"
		if _, err := svc.VerifyToken(tampered, secret); err == nil {
			t.Fatal("expected error for tampered token, got nil")
		}
	})
}
