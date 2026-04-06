package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/UtopikCode/quickspaces-control-plane/internal/config"
)

func TestHandlerE2EHealthAndStatus(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock db: %v", err)
	}
	defer db.Close()

	mock.ExpectPing()

	cfg := &config.Config{Debug: true}
	h := New(db, cfg)

	srv := httptest.NewServer(h)
	defer srv.Close()

	t.Run("health endpoint", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/api/v1/health")
		if err != nil {
			t.Fatalf("failed to call health endpoint: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected status 200, got %d", resp.StatusCode)
		}

		var body map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode health response: %v", err)
		}
		if body["status"] != "healthy" {
			t.Fatalf("expected status healthy, got %q", body["status"])
		}
	})

	t.Run("status endpoint", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/api/v1/status")
		if err != nil {
			t.Fatalf("failed to call status endpoint: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected status 200, got %d", resp.StatusCode)
		}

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
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unfulfilled sqlmock expectations: %v", err)
	}
}
