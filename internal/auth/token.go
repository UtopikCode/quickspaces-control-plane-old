package auth

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

// TokenGenerator generates secure random tokens.
type TokenGenerator struct{}

// NewTokenGenerator creates a new token generator.
func NewTokenGenerator() *TokenGenerator {
	return &TokenGenerator{}
}

// Generate creates a new random token of the given length.
func (tg *TokenGenerator) Generate(length int) (string, error) {
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// SessionToken represents an authenticated session.
type SessionToken struct {
	Token     string
	GitHubID  string
	ExpiresAt time.Time
	CreatedAt time.Time
}

// IsExpired checks if the token has expired.
func (st *SessionToken) IsExpired() bool {
	return time.Now().After(st.ExpiresAt)
}

// TTL returns the time-to-live remaining for the token.
func (st *SessionToken) TTL() time.Duration {
	return time.Until(st.ExpiresAt)
}
