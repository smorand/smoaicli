package http

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"

	"github.com/smorand/smoaicli/internal/config"
	"github.com/smorand/smoaicli/internal/logging"
)

// OAuth2TokenSource provides OAuth2 tokens for HTTP requests.
type OAuth2TokenSource struct {
	cfg    *config.AuthConfig
	logger *logging.Logger
	source oauth2.TokenSource
	mu     sync.Mutex
}

// NewOAuth2TokenSource creates a new OAuth2 token source.
func NewOAuth2TokenSource(cfg *config.AuthConfig, logger *logging.Logger) (*OAuth2TokenSource, error) {
	if cfg.ClientID == "" || cfg.ClientSecret == "" || cfg.TokenURL == "" {
		return nil, fmt.Errorf("OAuth2 requires client_id, client_secret, and token_url")
	}

	return &OAuth2TokenSource{
		cfg:    cfg,
		logger: logger.WithComponent("oauth2"),
	}, nil
}

// Token returns a valid OAuth2 access token.
func (t *OAuth2TokenSource) Token(ctx context.Context) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	// Create token source if needed
	if t.source == nil {
		ccConfig := &clientcredentials.Config{
			ClientID:     t.cfg.ClientID,
			ClientSecret: t.cfg.ClientSecret,
			TokenURL:     t.cfg.TokenURL,
			Scopes:       t.cfg.Scopes,
		}
		t.source = ccConfig.TokenSource(ctx)
	}

	// Get token (automatically refreshes if expired)
	token, err := t.source.Token()
	if err != nil {
		return "", fmt.Errorf("failed to get token: %w", err)
	}

	t.logger.Debug().
		Time("expiry", token.Expiry).
		Bool("valid", token.Valid()).
		Msg("Got OAuth2 token")

	return token.AccessToken, nil
}

// TokenWithRetry gets a token with retry on failure.
func (t *OAuth2TokenSource) TokenWithRetry(ctx context.Context, maxRetries int) (string, error) {
	var lastErr error

	for i := 0; i <= maxRetries; i++ {
		token, err := t.Token(ctx)
		if err == nil {
			return token, nil
		}

		lastErr = err
		t.logger.Warn().Err(err).Int("attempt", i+1).Msg("Failed to get token, retrying")

		// Wait before retry
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(time.Duration(i+1) * time.Second):
		}

		// Reset source to force new token fetch
		t.mu.Lock()
		t.source = nil
		t.mu.Unlock()
	}

	return "", fmt.Errorf("failed after %d retries: %w", maxRetries, lastErr)
}

// Invalidate forces a token refresh on the next call.
func (t *OAuth2TokenSource) Invalidate() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.source = nil
}
