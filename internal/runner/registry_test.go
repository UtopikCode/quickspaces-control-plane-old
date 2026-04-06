package runner

import (
	"testing"
	"time"
)

func TestNewRegistry(t *testing.T) {
	r := NewRegistry(nil)
	if r == nil {
		t.Fatal("expected registry to be non-nil")
	}
}

func TestRunnerHelpers(t *testing.T) {
	runner := &Runner{
		Status:        "online",
		MaxConcurrent: 5,
		CurrentCount:  2,
	}

	if !runner.IsOnline() {
		t.Error("expected runner to be online")
	}
	if !runner.HasCapacity() {
		t.Error("expected runner to have capacity")
	}

	if runner.IsHealthy(5 * time.Second) {
		t.Error("expected runner without heartbeat to be unhealthy")
	}

	heartbeat := time.Now()
	runner.LastHeartbeat = &heartbeat
	if !runner.IsHealthy(5 * time.Second) {
		t.Error("expected runner with recent heartbeat to be healthy")
	}
}
