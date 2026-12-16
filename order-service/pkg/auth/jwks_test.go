package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"order-service/pkg/config"

	"github.com/gin-gonic/gin"
	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jws"
	"github.com/lestrrat-go/jwx/v3/jwt"
)

type testAuthFixture struct {
	key      *rsa.PrivateKey
	jwksURL  string
	sign     func(userID, tokenType string, expiry time.Time) string
	requests *int
}

func newTestAuthFixture(t *testing.T) *testAuthFixture {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	publicJWK, err := jwk.Import(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := publicJWK.Set(jwk.KeyIDKey, "test-key"); err != nil {
		t.Fatal(err)
	}
	if err := publicJWK.Set(jwk.AlgorithmKey, jwa.RS256()); err != nil {
		t.Fatal(err)
	}
	if err := publicJWK.Set(jwk.KeyUsageKey, "sig"); err != nil {
		t.Fatal(err)
	}
	set := jwk.NewSet()
	if err := set.AddKey(publicJWK); err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(set)
	if err != nil {
		t.Fatal(err)
	}

	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	return &testAuthFixture{
		key:      key,
		jwksURL:  srv.URL,
		requests: &requests,
		sign: func(userID, tokenType string, expiry time.Time) string {
			tok, err := jwt.NewBuilder().
				Issuer("auth-service").
				Subject(userID).
				IssuedAt(time.Now()).
				Expiration(expiry).
				Claim("token_type", tokenType).
				Build()
			if err != nil {
				t.Fatal(err)
			}
			headers := jws.NewHeaders()
			if err := headers.Set(jws.KeyIDKey, "test-key"); err != nil {
				t.Fatal(err)
			}
			signed, err := jwt.Sign(tok, jwt.WithKey(jwa.RS256(), key, jws.WithProtectedHeaders(headers)))
			if err != nil {
				t.Fatal(err)
			}
			return string(signed)
		},
	}
}

func (f *testAuthFixture) verifier(t *testing.T) *Verifier {
	t.Helper()
	verifier, err := NewVerifier(config.AuthConfig{
		JWKSURL:  f.jwksURL,
		Issuer:   "auth-service",
		CacheTTL: time.Minute,
		Timeout:  time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	return verifier
}

func TestVerifier(t *testing.T) {
	fixture := newTestAuthFixture(t)
	verifier := fixture.verifier(t)

	t.Run("accepts valid access token and caches JWKS", func(t *testing.T) {
		token := fixture.sign("user-1", "access", time.Now().Add(time.Hour))
		for i := 0; i < 2; i++ {
			userID, err := verifier.Verify(context.Background(), token)
			if err != nil {
				t.Fatalf("Verify returned error: %v", err)
			}
			if userID != "user-1" {
				t.Errorf("got user id %q, want user-1", userID)
			}
		}
		if *fixture.requests != 1 {
			t.Errorf("got %d JWKS requests, want 1", *fixture.requests)
		}
	})

	t.Run("rejects refresh token", func(t *testing.T) {
		token := fixture.sign("user-1", "refresh", time.Now().Add(time.Hour))
		if _, err := verifier.Verify(context.Background(), token); err == nil {
			t.Fatal("expected refresh token to be rejected")
		}
	})

	t.Run("rejects expired token", func(t *testing.T) {
		token := fixture.sign("user-1", "access", time.Now().Add(-time.Hour))
		if _, err := verifier.Verify(context.Background(), token); err == nil {
			t.Fatal("expected expired token to be rejected")
		}
	})

	t.Run("rejects token signed with unknown key", func(t *testing.T) {
		other, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatal(err)
		}
		tok, err := jwt.NewBuilder().
			Issuer("auth-service").
			Subject("user-1").
			Expiration(time.Now().Add(time.Hour)).
			Claim("token_type", "access").
			Build()
		if err != nil {
			t.Fatal(err)
		}
		headers := jws.NewHeaders()
		if err := headers.Set(jws.KeyIDKey, "test-key"); err != nil {
			t.Fatal(err)
		}
		signed, err := jwt.Sign(tok, jwt.WithKey(jwa.RS256(), other, jws.WithProtectedHeaders(headers)))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := verifier.Verify(context.Background(), string(signed)); err == nil {
			t.Fatal("expected token signed with unknown key to be rejected")
		}
	})
}

func TestGinMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fixture := newTestAuthFixture(t)
	verifier := fixture.verifier(t)
	token := fixture.sign("user-1", "access", time.Now().Add(time.Hour))

	router := gin.New()
	router.Use(verifier.GinMiddleware())
	router.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"user_id": c.GetString("user_id"),
			"ctx_id":  UserIDFromContext(c.Request.Context()),
		})
	})

	t.Run("rejects missing token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("got status %d, want 401", rec.Code)
		}
	})

	t.Run("accepts bearer token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want 200; body: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("accepts access_token cookie", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want 200; body: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("falls back to cookie when bearer header is empty", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer ")
		req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want 200; body: %s", rec.Code, rec.Body.String())
		}
	})
}
