package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/UtopikCode/quickspaces-control-plane/internal/auth"
)

func TestProviderMiddlewareAndContextHelpers(t *testing.T) {
	pm := auth.NewManager(map[auth.ProviderType]auth.RepoProvider{})
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := GetProviderManager(r); got != pm {
			t.Errorf("expected provider manager in context")
		}
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://example.com", nil)
	w := httptest.NewRecorder()

	ProviderMiddleware(pm)(next).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}

func TestAuthMiddlewareRejectsMissingAuthorization(t *testing.T) {
	ts := NewInMemoryTokenStore()
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://example.com", nil)
	w := httptest.NewRecorder()

	AuthMiddleware(ts)(next).ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestAuthMiddlewareAcceptsValidToken(t *testing.T) {
	ts := NewInMemoryTokenStore()
	token := "valid-token"
	st := &auth.SessionToken{Token: token, ExpiresAt: time.Now().Add(time.Hour)}
	if err := ts.Store(context.Background(), st); err != nil {
		t.Fatalf("failed to store token: %v", err)
	}

	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if GetSessionToken(r) == nil {
			t.Error("expected session token in request context")
		}
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://example.com", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	AuthMiddleware(ts)(next).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !called {
		t.Fatal("expected next handler to be called")
	}
}
