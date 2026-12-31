package containeralerts

import (
	"testing"
	"time"
)

var start = time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)

func api(change func(*Container)) []Container {
	c := Container{ID: "a", Name: "api", State: "running", Health: "healthy", RestartPolicy: "always"}
	if change != nil {
		change(&c)
	}
	return []Container{c}
}

func expect(t *testing.T, events []Event, want ...Problem) {
	t.Helper()
	if len(events) != len(want) {
		t.Fatalf("got %v, want %v", events, want)
	}
	for i, e := range events {
		if e.Problem != want[i] {
			t.Fatalf("got %q, want %q", e.Problem, want[i])
		}
	}
}

func TestAStoppedContainerIsReportedOnceAfterAMinute(t *testing.T) {
	tracker := NewTracker()
	stopped := api(func(c *Container) { c.State = "exited" })
	tracker.Observe(start, api(nil))
	tracker.Observe(start, stopped)
	expect(t, tracker.Due(start.Add(30*time.Second)))

	events := tracker.Due(start.Add(time.Minute))
	expect(t, events, Stopped)
	expect(t, tracker.Due(start.Add(time.Minute)), Stopped) // Kept until it is sent.
	tracker.MarkSent(events)
	expect(t, tracker.Due(start.Add(time.Hour)))

	tracker.Observe(start.Add(time.Hour), api(nil))
	expect(t, tracker.Due(start.Add(time.Hour)), None)
}

func TestADeploymentStaysQuiet(t *testing.T) {
	tracker := NewTracker()
	tracker.Observe(start, api(nil))
	tracker.Observe(start.Add(15*time.Second), nil)
	tracker.Observe(start.Add(30*time.Second), api(func(c *Container) { c.ID, c.Health = "b", "starting" }))
	tracker.Observe(start.Add(2*time.Minute), api(func(c *Container) { c.ID = "b" }))
	expect(t, tracker.Due(start.Add(time.Hour)))
}

func TestACrashLoopIsOneAlert(t *testing.T) {
	tracker := NewTracker()
	restarts := func(n int) []Container { return api(func(c *Container) { c.RestartCount = n }) }
	tracker.Observe(start, restarts(0))
	tracker.Observe(start, restarts(1))
	events := tracker.Due(start)
	expect(t, events, Crashed)
	tracker.MarkSent(events)

	again := start.Add(2 * time.Minute)
	tracker.Observe(again, restarts(2))
	expect(t, tracker.Due(again))

	steady := again.Add(stableAfter)
	tracker.Observe(steady, restarts(2))
	expect(t, tracker.Due(steady), None)
}

func TestOneOffJobsAreIgnored(t *testing.T) {
	tracker := NewTracker()
	tracker.Observe(start, api(func(c *Container) { c.State, c.RestartPolicy = "exited", "no" }))
	tracker.Observe(start.Add(time.Hour), nil)
	expect(t, tracker.Due(start.Add(time.Hour)))
}
