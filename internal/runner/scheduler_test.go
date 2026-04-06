package runner

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func newMockRegistry(t *testing.T) (*Registry, sqlmock.Sqlmock, func()) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}

	return &Registry{db: db}, mock, func() {
		_ = db.Close()
	}
}

func TestScheduleReturnsNoRunnersAvailable(t *testing.T) {
	reg, mock, closeDB := newMockRegistry(t)
	defer closeDB()

	mock.ExpectQuery(regexp.QuoteMeta(listRunnersStatusQuery)).WithArgs("online").WillReturnRows(
		sqlmock.NewRows([]string{"id", "runner_id", "status", "max_concurrent", "current_count", "region", "cost_tier", "container_runtime", "last_heartbeat", "cert_fingerprint", "public_key", "operator", "registered_at", "updated_at"}),
	)

	scheduler := NewScheduler(reg)
	_, err := scheduler.Schedule(context.Background(), "workspace", ScheduleConstraints{})
	if !errors.Is(err, ErrNoRunnersAvailable) {
		t.Fatalf("expected ErrNoRunnersAvailable, got %v", err)
	}
}

func TestScheduleReturnsBestRunner(t *testing.T) {
	reg, mock, closeDB := newMockRegistry(t)
	defer closeDB()

	now := time.Now()
	mock.ExpectQuery(regexp.QuoteMeta(listRunnersStatusQuery)).WithArgs("online").WillReturnRows(
		sqlmock.NewRows([]string{"id", "runner_id", "status", "max_concurrent", "current_count", "region", "cost_tier", "container_runtime", "last_heartbeat", "cert_fingerprint", "public_key", "operator", "registered_at", "updated_at"}).
			AddRow(1, "one", "online", 2, 2, "us-east", "gold", "docker", now, nil, nil, nil, now, now).
			AddRow(2, "two", "online", 2, 1, "us-east", "gold", "docker", now, nil, nil, nil, now, now),
	)

	scheduler := NewScheduler(reg)
	runner, err := scheduler.Schedule(context.Background(), "workspace", ScheduleConstraints{Region: "us-east"})
	if err != nil {
		t.Fatalf("expected runner, got error: %v", err)
	}
	if runner.RunnerID != "two" {
		t.Fatalf("expected runner two, got %s", runner.RunnerID)
	}
}
