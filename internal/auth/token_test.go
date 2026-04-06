package auth

import (
	"encoding/hex"
	"testing"
	"time"
)

func TestTokenGeneratorGenerate(t *testing.T) {
	tg := NewTokenGenerator()
	token, err := tg.Generate(16)
	if err != nil {
		t.Fatalf("expected no error generating token, got %v", err)
	}
	if token == "" {
		t.Fatal("expected generated token to be non-empty")
	}
	if len(token) != 32 {
		t.Fatalf("expected token length 32, got %d", len(token))
	}
	if _, err := hex.DecodeString(token); err != nil {
		t.Fatalf("expected generated token to be valid hex, got error: %v", err)
	}
}

func TestSessionTokenExpirationAndTTL(t *testing.T) {
	now := time.Now()

	expired := &SessionToken{ExpiresAt: now.Add(-time.Minute)}
	if !expired.IsExpired() {
		t.Fatal("expected expired token to report as expired")
	}
	if expired.TTL() >= 0 {
		t.Fatalf("expected expired token TTL to be negative, got %v", expired.TTL())
	}

	valid := &SessionToken{ExpiresAt: now.Add(time.Minute)}
	if valid.IsExpired() {
		t.Fatal("expected valid token not to be expired")
	}
	if ttl := valid.TTL(); ttl <= 0 {
		t.Fatalf("expected valid token TTL to be positive, got %v", ttl)
	}
}
