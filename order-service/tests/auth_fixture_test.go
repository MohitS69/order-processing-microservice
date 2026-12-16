package tests

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jws"
	"github.com/lestrrat-go/jwx/v3/jwt"
)

type orderAuthFixture struct {
	jwksURL string
	sign    func(userID, tokenType string, expiry time.Time) string
}

func newOrderAuthFixture(t *testing.T) *orderAuthFixture {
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

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	return &orderAuthFixture{
		jwksURL: srv.URL,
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
