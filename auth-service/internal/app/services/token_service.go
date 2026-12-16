package services

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"time"

	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jws"
	"github.com/lestrrat-go/jwx/v3/jwt"
)

const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
	keyID            = "auth-service-key-1"
)

type JwtTokenService struct {
	issuer     string
	privateKey *rsa.PrivateKey
	jwks       jwk.Set
}

func NewTokenService(issuer string, privateKeyPEM []byte) (*JwtTokenService, error) {
	privateKey, err := parseRSAPrivateKey(privateKeyPEM)
	if err != nil {
		return nil, err
	}

	publicJWK, err := jwk.Import(&privateKey.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("failed to import public key: %w", err)
	}
	if err := publicJWK.Set(jwk.KeyIDKey, keyID); err != nil {
		return nil, err
	}
	if err := publicJWK.Set(jwk.AlgorithmKey, jwa.RS256()); err != nil {
		return nil, err
	}
	if err := publicJWK.Set(jwk.KeyUsageKey, "sig"); err != nil {
		return nil, err
	}

	keySet := jwk.NewSet()
	if err := keySet.AddKey(publicJWK); err != nil {
		return nil, err
	}

	return &JwtTokenService{
		issuer:     issuer,
		privateKey: privateKey,
		jwks:       keySet,
	}, nil
}

func parseRSAPrivateKey(privateKeyPEM []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(privateKeyPEM)
	if block == nil {
		return nil, errors.New("failed to decode private key PEM")
	}

	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}

	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("private key is not RSA")
	}
	return key, nil
}

func (s *JwtTokenService) GenerateToken(userID string, tokenType string) (string, error) {
	tok, err := jwt.NewBuilder().
		Issuer(s.issuer).
		IssuedAt(time.Now()).
		Expiration(time.Now().Add(24*time.Hour)).
		Subject(userID).
		Claim("token_type", tokenType).
		Build()
	if err != nil {
		return "", fmt.Errorf("failed to build token: %w", err)
	}

	headers := jws.NewHeaders()
	if err := headers.Set(jws.KeyIDKey, keyID); err != nil {
		return "", fmt.Errorf("failed to set key id: %w", err)
	}

	signed, err := jwt.Sign(tok, jwt.WithKey(jwa.RS256(), s.privateKey, jws.WithProtectedHeaders(headers)))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return string(signed), nil
}

func (s *JwtTokenService) VerifyToken(tokenStr string, tokenType string) (string, error) {
	tok, err := jwt.Parse([]byte(tokenStr),
		jwt.WithKeySet(s.jwks),
		jwt.WithValidate(true),
		jwt.WithIssuer(s.issuer),
	)
	if err != nil {
		return "", fmt.Errorf("failed to parse token: %w", err)
	}

	var claimType string
	if err := tok.Get("token_type", &claimType); err != nil || claimType != tokenType {
		return "", errors.New("invalid token type")
	}

	sub, ok := tok.Subject()
	if !ok || sub == "" {
		return "", errors.New("token subject is missing")
	}
	return sub, nil
}

func (s *JwtTokenService) JWKSJSON() ([]byte, error) {
	return json.Marshal(s.jwks)
}
