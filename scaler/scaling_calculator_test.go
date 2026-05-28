package scaler

import (
	"testing"
	"time"

	"github.com/buildkite/buildkite-agent-scaler/buildkite"
)

func TestBacklogDelayGate(t *testing.T) {
	t.Run("zero delay leaves scheduled untouched", func(t *testing.T) {
		sc := ScalingCalculator{
			scheduledJobsOnly: true,
			agentsPerInstance: 1,
			backlogDelay:      0,
		}
		got := sc.DesiredCount(&buildkite.AgentMetrics{ScheduledJobs: 7}, &AutoscaleGroupDetails{})
		if got != 7 {
			t.Fatalf("want 7, got %d", got)
		}
	})

	t.Run("first observation of backlog is suppressed", func(t *testing.T) {
		sc := ScalingCalculator{
			scheduledJobsOnly: true,
			agentsPerInstance: 1,
			backlogDelay:      90 * time.Second,
		}
		got := sc.DesiredCount(&buildkite.AgentMetrics{ScheduledJobs: 7}, &AutoscaleGroupDetails{})
		if got != 0 {
			t.Fatalf("want 0 (gate active), got %d", got)
		}
		if sc.backlogSeenAt.IsZero() {
			t.Fatalf("backlogSeenAt should have been set on first positive observation")
		}
	})

	t.Run("backlog held longer than delay releases the gate", func(t *testing.T) {
		sc := ScalingCalculator{
			scheduledJobsOnly: true,
			agentsPerInstance: 1,
			backlogDelay:      90 * time.Second,
			backlogSeenAt:     time.Now().Add(-2 * time.Minute),
		}
		got := sc.DesiredCount(&buildkite.AgentMetrics{ScheduledJobs: 7}, &AutoscaleGroupDetails{})
		if got != 7 {
			t.Fatalf("want 7 (gate released), got %d", got)
		}
	})

	t.Run("clearing scheduled resets the gate", func(t *testing.T) {
		sc := ScalingCalculator{
			scheduledJobsOnly: true,
			agentsPerInstance: 1,
			backlogDelay:      90 * time.Second,
			backlogSeenAt:     time.Now().Add(-2 * time.Minute),
		}
		_ = sc.DesiredCount(&buildkite.AgentMetrics{ScheduledJobs: 0}, &AutoscaleGroupDetails{})
		if !sc.backlogSeenAt.IsZero() {
			t.Fatalf("backlogSeenAt should reset when scheduled drops to zero")
		}

		got := sc.DesiredCount(&buildkite.AgentMetrics{ScheduledJobs: 7}, &AutoscaleGroupDetails{})
		if got != 0 {
			t.Fatalf("want 0 (gate restarted after backlog cleared), got %d", got)
		}
	})

	t.Run("running jobs still count when gate suppresses scheduled and scheduledJobsOnly is off", func(t *testing.T) {
		sc := ScalingCalculator{
			scheduledJobsOnly: false,
			agentsPerInstance: 1,
			backlogDelay:      90 * time.Second,
		}
		got := sc.DesiredCount(&buildkite.AgentMetrics{ScheduledJobs: 7, RunningJobs: 4}, &AutoscaleGroupDetails{})
		if got != 4 {
			t.Fatalf("want 4 (scheduled suppressed, running counted), got %d", got)
		}
	})
}
