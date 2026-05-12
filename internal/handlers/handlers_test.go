package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/utopikcode/quickspaces-control-plane/internal/config"
)

func TestHealthEndpoint(t *testing.T) {
	cfg := &config.Config{Environment: "development"}
	h := NewAPIHandler(cfg, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	res := httptest.NewRecorder()

	h.Health(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.Code)
	}

	if !strings.Contains(res.Body.String(), `"status":"healthy"`) {
		t.Fatalf("unexpected body: %s", res.Body.String())
	}
}

func TestCreateWorkspaceAndGetWorkspace(t *testing.T) {
	cfg := &config.Config{Environment: "development"}
	h := NewAPIHandler(cfg, (*pgxpool.Pool)(nil))

	payload := `{"name":"test-workspace","ownerId":"owner-123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/workspaces", strings.NewReader(payload))
	res := httptest.NewRecorder()

	h.CreateWorkspace(res, req)

	if res.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", res.Code)
	}

	if !strings.Contains(res.Body.String(), `"name":"test-workspace"`) {
		t.Fatalf("unexpected response body: %s", res.Body.String())
	}
}

func TestAuthTokenProducesJwt(t *testing.T) {
	cfg := &config.Config{
		JwtSigningKey: "supersecret",
		JwtIssuer:     "quickspaces",
		JwtAudience:   "quickspaces-audience",
	}
	h := NewAPIHandler(cfg, (*pgxpool.Pool)(nil))

	form := strings.NewReader("code=test-code")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/oauth/token", form)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res := httptest.NewRecorder()

	h.AuthToken(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.Code)
	}

	if !strings.Contains(res.Body.String(), `"access_token"`) {
		t.Fatalf("unexpected response body: %s", res.Body.String())
	}
}
