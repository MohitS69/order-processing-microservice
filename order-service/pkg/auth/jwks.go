package auth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"order-service/pkg/config"
	"sync"
	"time"

	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jwt"
)

type Verifier struct {
	jwksURL  string
	issuer   string
	client   *http.Client
	cacheTTL time.Duration

	mu        sync.RWMutex
	keySet    jwk.Set
	fetchedAt time.Time
}

func NewVerifier(cfg config.AuthConfig) (*Verifier, error) {
	if cfg.JWKSURL == "" {
		return nil, errors.New("auth.jwks_url is required")
	}
	cacheTTL := cfg.CacheTTL
	if cacheTTL <= 0 {
		cacheTTL = 5 * time.Minute
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	return &Verifier{
		jwksURL:  cfg.JWKSURL,
		issuer:   cfg.Issuer,
		client:   &http.Client{Timeout: timeout},
		cacheTTL: cacheTTL,
	}, nil
}

func (v *Verifier) Verify(ctx context.Context, tokenStr string) (string, error) {
	keySet, err := v.getKeySet(ctx, false)
	if err != nil {
		return "", err
	}

	tok, err := v.parseToken(tokenStr, keySet)
	if err != nil {
		refreshed, refreshErr := v.getKeySet(ctx, true)
		if refreshErr != nil {
			return "", err
		}
		tok, err = v.parseToken(tokenStr, refreshed)
		if err != nil {
			return "", err
		}
	}

	var tokenType string
	if err := tok.Get("token_type", &tokenType); err != nil || tokenType != "access" {
		return "", errors.New("invalid token type")
	}

	subject, ok := tok.Subject()
	if !ok || subject == "" {
		return "", errors.New("token subject is missing")
	}
	return subject, nil
}

func (v *Verifier) parseToken(tokenStr string, keySet jwk.Set) (jwt.Token, error) {
	options := []jwt.ParseOption{
		jwt.WithKeySet(keySet),
		jwt.WithValidate(true),
	}
	if v.issuer != "" {
		options = append(options, jwt.WithIssuer(v.issuer))
	}
	return jwt.Parse([]byte(tokenStr), options...)
}

func (v *Verifier) getKeySet(ctx context.Context, force bool) (jwk.Set, error) {
	v.mu.RLock()
	if !force && v.keySet != nil && time.Since(v.fetchedAt) < v.cacheTTL {
		keySet := v.keySet
		v.mu.RUnlock()
		return keySet, nil
	}
	v.mu.RUnlock()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.jwksURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create JWKS request: %w", err)
	}
	resp, err := v.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch JWKS: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch JWKS: status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("failed to read JWKS: %w", err)
	}
	keySet, err := jwk.Parse(body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse JWKS: %w", err)
	}

	v.mu.Lock()
	v.keySet = keySet
	v.fetchedAt = time.Now()
	v.mu.Unlock()
	return keySet, nil
}
