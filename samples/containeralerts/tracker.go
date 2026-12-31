// Package containeralerts decides when to tell staff that one of the server's
// containers stopped, crashed, disappeared or turned unhealthy, and again when it
// is back. It only decides what to say: reading the containers and posting the
// messages happen elsewhere, so every rule can be tested without either.
package containeralerts

import (
	"regexp"
	"slices"
	"strings"
	"time"
)

// Problem is what is wrong with a container.
type Problem string

// The problems a container can have. None means it is fine.
const (
	None      Problem = ""
	Stopped   Problem = "stopped"
	Missing   Problem = "missing"
	Crashed   Problem = "crashed"
	Unhealthy Problem = "unhealthy"
)

const (
	// grace is how long a container may be down before staff are told. A
	// deploy replaces containers within this time.
	grace = time.Minute
	// stableAfter is how long a crashed container must keep running before it
	// counts as back, so a crash loop is one alert and not dozens.
	stableAfter = 3 * time.Minute
)

// composeTemporaryName matches the name Compose gives a container while it is
// being replaced: twelve hex digits in front of the real name.
var composeTemporaryName = regexp.MustCompile(`^[0-9a-f]{12}_`)

// Container is one container as Docker reports it.
type Container struct {
	ID            string
	Name          string
	State         string
	Health        string
	RestartPolicy string
	RestartCount  int
}

// watched reports whether the container is meant to run all the time. One-off
// jobs, such as database updates, have no restart policy and end normally.
func (c Container) watched() bool {
	keepsRunning := c.RestartPolicy == "always" || c.RestartPolicy == "unless-stopped"
	return keepsRunning && !composeTemporaryName.MatchString(c.Name)
}

// Event is one change staff should hear about. Problem is None when the
// container is back to normal.
type Event struct {
	Name    string
	Problem Problem
	Since   time.Time
}

type record struct {
	id           string
	restartCount int
	lastCrash    time.Time
	problem      Problem
	since        time.Time
	alerted      bool
}

// Tracker remembers each container between checks. It is not safe for
// concurrent use.
type Tracker struct {
	records map[string]*record
}

// NewTracker returns a Tracker that has seen no containers yet.
func NewTracker() *Tracker {
	return &Tracker{records: map[string]*record{}}
}

// Observe records the containers seen at now. A container seen before and
// absent from the list counts as missing.
func (t *Tracker) Observe(now time.Time, containers []Container) {
	seen := map[string]bool{}
	for _, c := range containers {
		if !c.watched() {
			continue
		}
		seen[c.Name] = true
		r, known := t.records[c.Name]
		if !known {
			r = &record{}
			t.records[c.Name] = r
		}
		r.observe(now, c)
	}
	for name, r := range t.records {
		if !seen[name] {
			r.set(now, Missing)
		}
	}
}

func (r *record) observe(now time.Time, c Container) {
	if r.id != c.ID {
		// A new container under the same name starts its own restart count.
		r.id, r.restartCount, r.lastCrash = c.ID, c.RestartCount, time.Time{}
	}
	if c.State == "restarting" || c.RestartCount > r.restartCount {
		r.lastCrash = now
	}
	r.restartCount = c.RestartCount

	switch {
	case !r.lastCrash.IsZero() && now.Sub(r.lastCrash) < stableAfter:
		r.set(now, Crashed)
	case c.State != "running":
		r.set(now, Stopped)
	case c.Health == "unhealthy":
		r.set(now, Unhealthy)
	case c.Health == "starting" && r.alerted:
		// Not proven healthy yet: hold the "back to normal" message.
	default:
		r.set(now, None)
	}
}

func (r *record) set(now time.Time, problem Problem) {
	if r.problem == None && problem != None && !r.alerted {
		r.since = now
	}
	r.problem = problem
}

// Due lists what staff have not been told yet, by name. It keeps returning an
// event until MarkSent, so a failed Slack post is tried again.
func (t *Tracker) Due(now time.Time) []Event {
	var events []Event
	for name, r := range t.records {
		isDown := r.problem != None
		waited := r.problem == Crashed || now.Sub(r.since) >= grace
		if isDown == r.alerted || (isDown && !waited) {
			continue
		}
		events = append(events, Event{Name: name, Problem: r.problem, Since: r.since})
	}
	slices.SortFunc(events, func(a, b Event) int { return strings.Compare(a.Name, b.Name) })
	return events
}

// MarkSent records that staff were told about events.
func (t *Tracker) MarkSent(events []Event) {
	for _, e := range events {
		if r, ok := t.records[e.Name]; ok {
			r.alerted = e.Problem != None
		}
	}
}
