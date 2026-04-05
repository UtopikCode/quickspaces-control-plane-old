package runner

import (
	"context"
	"fmt"
	"time"
)

// Scheduler assigns workspaces to runners.
type Scheduler struct {
	registry *Registry
}

// NewScheduler creates a new scheduler.
func NewScheduler(registry *Registry) *Scheduler {
	return &Scheduler{registry: registry}
}

// Schedule finds an appropriate runner for a workspace and assigns it.
func (s *Scheduler) Schedule(ctx context.Context, workspaceID string, constraints ScheduleConstraints) (*Runner, error) {
	// Get all online runners
	runners, err := s.registry.ListRunners(ctx, "online")
	if err != nil {
		return nil, fmt.Errorf("failed to list runners: %w", err)
	}

	if len(runners) == 0 {
		return nil, fmt.Errorf("no runners available")
	}

	// Filter runners by constraints and capacity
	var candidates []*Runner
	for _, runner := range runners {
		if !runner.HasCapacity() {
			continue
		}

		if !s.matchesConstraints(runner, constraints) {
			continue
		}

		if !runner.IsHealthy(30 * time.Second) {
			continue
		}

		candidates = append(candidates, runner)
	}

	if len(candidates) == 0 {
		return nil, fmt.Errorf("no suitable runners found")
	}

	// Simple round-robin: select the runner with the lowest current count
	best := candidates[0]
	for _, candidate := range candidates[1:] {
		if candidate.CurrentCount < best.CurrentCount {
			best = candidate
		}
	}

	return best, nil
}

// matchesConstraints checks if a runner matches the given scheduling constraints.
func (s *Scheduler) matchesConstraints(runner *Runner, constraints ScheduleConstraints) bool {
	if constraints.Region != "" && runner.Region != nil && *runner.Region != constraints.Region {
		return false
	}

	if constraints.MinCostTier != "" && runner.CostTier != nil && *runner.CostTier < constraints.MinCostTier {
		return false
	}

	if len(constraints.RequiredFeatures) > 0 && runner.ContainerRuntime != nil {
		// This is a simplified check; in production, match against runner capabilities
		for _, feature := range constraints.RequiredFeatures {
			if feature == "gpu" && *runner.ContainerRuntime == "docker" {
				// Example: assume docker runners can handle GPU
				continue
			}
		}
	}

	return true
}

// ScheduleConstraints defines constraints for scheduling a workspace.
type ScheduleConstraints struct {
	Region           string
	MinCostTier      string
	RequiredFeatures []string
}

// DefaultScheduleConstraints returns default constraints.
func DefaultScheduleConstraints() ScheduleConstraints {
	return ScheduleConstraints{}
}
