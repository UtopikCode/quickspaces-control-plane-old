package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/UtopikCode/quickspaces-control-plane/internal/config"
)

func newE2EHandlerServer(t *testing.T) (string, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock db: %v", err)
	}

	mock.ExpectPing()

	cfg := &config.Config{Debug: true}
	h := New(db, cfg)

	srv := httptest.NewServer(h)

	cleanup := func() {
		srv.Close()
		_ = db.Close()
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unfulfilled sqlmock expectations: %v", err)
		}
	}

	return srv.URL, cleanup
}

func doGet(t *testing.T, url string) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("failed to call endpoint: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		if cerr := resp.Body.Close(); cerr != nil {
			t.Fatalf("failed to close response body: %v", cerr)
		}
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	return resp
}

func TestHandlerE2EHealth(t *testing.T) {
	baseURL, cleanup := newE2EHandlerServer(t)
	defer cleanup()

	resp := doGet(t, baseURL+"/api/v1/health")
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			t.Fatalf("failed to close health response body: %v", cerr)
		}
	}()

	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode health response: %v", err)
	}
	if body["status"] != "healthy" {
		t.Fatalf("expected status healthy, got %q", body["status"])
	}
}

func TestHandlerE2EStatus(t *testing.T) {
	baseURL, cleanup := newE2EHandlerServer(t)
	defer cleanup()

	resp := doGet(t, baseURL+"/api/v1/status")
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			t.Fatalf("failed to close status response body: %v", cerr)
		}
	}()

	var body map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode status response: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("expected status ok, got %v", body["status"])
	}
	if body["debug"] != true {
		t.Fatalf("expected debug true, got %v", body["debug"])
	}
}
