package services

import (
	"fmt"
	"time"

	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwt"
)

type JwtTokenService struct {
	issuer             string
}

func NewTokenService(issuer string) *JwtTokenService {
	return &JwtTokenService{
		issuer:             issuer,
	}
}

func (s *JwtTokenService) GenerateToken(userID string, secret []byte) (string, error) {
	tok, err := jwt.NewBuilder().
		Issuer(s.issuer).
		IssuedAt(time.Now()).
		Expiration(time.Now().Add(24 * time.Hour)).
		Subject(userID).
		Build()

	if err != nil {
		return "", fmt.Errorf("failed to build token: %w", err)
	}

	signed, err := jwt.Sign(tok, jwt.WithKey(jwa.HS256(), secret))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return string(signed), nil
}

func (s *JwtTokenService) VerifyToken(tokenStr string, secret []byte) (string, error) {
	tok, err := jwt.Parse([]byte(tokenStr), jwt.WithKey(jwa.HS256(), secret))
	if err != nil {
		return "", fmt.Errorf("failed to parse token: %w", err)
	}

	sub, _ := tok.Subject()
	return sub, nil
}
