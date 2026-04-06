package api

import (
	"context"
	"net/http"

	"github.com/UtopikCode/quickspaces-control-plane/internal/auth"
)

// contextKey is used for context values to avoid collisions.
type contextKey string

const (
	contextProviderManager contextKey = "provider_manager"
	contextProvider        contextKey = "provider"
	contextProviderToken   contextKey = "provider_token"
	contextSessionToken    contextKey = "session_token"
)

// ProviderMiddleware adds provider manager to request context.
func ProviderMiddleware(pm *auth.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), contextProviderManager, pm)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetProviderManager retrieves the provider manager from context.
func GetProviderManager(r *http.Request) *auth.Manager {
	pm, ok := r.Context().Value(contextProviderManager).(*auth.Manager)
	if !ok {
		return nil
	}
	return pm
}

// SetProvider adds a provider to the request context.
func SetProvider(r *http.Request, provider auth.RepoProvider) *http.Request {
	ctx := context.WithValue(r.Context(), contextProvider, provider)
	return r.WithContext(ctx)
}

// GetProvider retrieves a provider from context.
//
//nolint:ireturn
func GetProvider(r *http.Request) auth.RepoProvider {
	provider, ok := r.Context().Value(contextProvider).(auth.RepoProvider)
	if !ok {
		return nil
	}
	return provider
}

// SetProviderToken adds provider token to context (for post-auth API calls).
func SetProviderToken(r *http.Request, token string) *http.Request {
	ctx := context.WithValue(r.Context(), contextProviderToken, token)
	return r.WithContext(ctx)
}

// GetProviderToken retrieves provider token from context.
func GetProviderToken(r *http.Request) string {
	token, ok := r.Context().Value(contextProviderToken).(string)
	if !ok {
		return ""
	}
	return token
}

// SetSessionToken adds session token to context.
func SetSessionToken(r *http.Request, st *auth.SessionToken) *http.Request {
	ctx := context.WithValue(r.Context(), contextSessionToken, st)
	return r.WithContext(ctx)
}

// GetSessionToken retrieves session token from context.
func GetSessionToken(r *http.Request) *auth.SessionToken {
	st, ok := r.Context().Value(contextSessionToken).(*auth.SessionToken)
	if !ok {
		return nil
	}
	return st
}

// AuthMiddleware validates session tokens from Authorization header.
// Bearer tokens are expected to be control-plane session tokens.
// Returns 401 if token is invalid or expired.
func AuthMiddleware(tokenStore TokenStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract token from "Bearer <token>" header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				writeJSON(w, http.StatusUnauthorized, ErrorResponse{
					Error: "unauthorized",
					Code:  http.StatusUnauthorized,
				})
				return
			}

			// Parse "Bearer <token>"
			var token string
			if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
				token = authHeader[7:]
			} else {
				writeJSON(w, http.StatusUnauthorized, ErrorResponse{
					Error: "unauthorized",
					Code:  http.StatusUnauthorized,
				})
				return
			}

			// Validate token
			sessionToken, err := tokenStore.Get(r.Context(), token)
			if err != nil || sessionToken.IsExpired() {
				writeJSON(w, http.StatusUnauthorized, ErrorResponse{
					Error: "unauthorized",
					Code:  http.StatusUnauthorized,
				})
				return
			}

			// Add to context for handler use
			ctx := context.WithValue(r.Context(), contextSessionToken, sessionToken)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// TokenStore abstracts session token persistence.
type TokenStore interface {
	// Store saves a session token
	Store(ctx context.Context, token *auth.SessionToken) error
	// Get retrieves a session token
	Get(ctx context.Context, tokenStr string) (*auth.SessionToken, error)
	// Delete removes a session token
	Delete(ctx context.Context, tokenStr string) error
}

// InMemoryTokenStore is a simple in-memory token store for single-node deployments.
// For distributed systems, use a persistent store (Redis, database, etc.).
type InMemoryTokenStore struct {
	tokens map[string]*auth.SessionToken
}

// NewInMemoryTokenStore creates a new in-memory token store.
func NewInMemoryTokenStore() *InMemoryTokenStore {
	return &InMemoryTokenStore{
		tokens: make(map[string]*auth.SessionToken),
	}
}

// Store saves a token.
func (ts *InMemoryTokenStore) Store(_ context.Context, token *auth.SessionToken) error {
	ts.tokens[token.Token] = token
	return nil
}

// Get retrieves a token.
func (ts *InMemoryTokenStore) Get(_ context.Context, tokenStr string) (*auth.SessionToken, error) {
	token, ok := ts.tokens[tokenStr]
	if !ok {
		return nil, auth.ErrInvalidToken
	}
	return token, nil
}

// Delete removes a token.
func (ts *InMemoryTokenStore) Delete(_ context.Context, tokenStr string) error {
	delete(ts.tokens, tokenStr)
	return nil
}
