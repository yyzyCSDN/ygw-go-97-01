package stacker

import (
	"testing"
	"time"

	"coalconveyor/internal/belt"
	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
	"coalconveyor/internal/record"
	"coalconveyor/internal/seq"
)

// stubDriver is a minimal belt.Driver for tests: starts/stops succeed instantly.
type stubDriver struct{}

func (stubDriver) Start(string) error { return nil }
func (stubDriver) Stop(string) error  { return nil }
func (stubDriver) Healthy(string) bool { return true }

// waitFor polls the stacker's state until it reaches the wanted value or a
// short deadline passes. The belt/stacker machinery is event-driven and
// asynchronous (bus dispatch loop runs on its own goroutine), so polling the
// observable result is both necessary and race-free.
func waitFor(t *testing.T, link *Linkage, id string, want model.StackerState) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if link.Snapshot()[id] == want {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("stacker %s never reached %s (last=%s)", id, want, link.Snapshot()[id])
}

// TestFollowBeltStopsWhenBeltStops reproduces the reported defect: after the
// belt transitions out of Running (here via Stop -> Idle), the stacker
// linkage must read the latest belt state and leave Stacking, instead of
// continuing to stack against a stale Running view.
func TestFollowBeltStopsWhenBeltStops(t *testing.T) {
	const id = "b1"
	ids := []string{id}

	store := belt.NewMemStore(ids)
	bus := event.NewBus(64)
	bus.Start()
	defer bus.Stop()

	svc := belt.NewService(store, bus, stubDriver{}, 250*time.Millisecond)
	dispatch := seq.NewDispatcher(svc, bus, 5*time.Second)

	rec, err := record.NewRecorder(t.TempDir(), 100, bus)
	if err != nil {
		t.Fatalf("new recorder: %v", err)
	}
	link := NewLinkage(bus, dispatch, rec)

	// Drive the belt to Running. Each state event triggers the dispatcher's
	// refreshView (refreshing the cached view) and the stacker's FollowBelt.
	if err := svc.Start(id); err != nil {
		t.Fatalf("start: %v", err)
	}
	waitFor(t, link, id, model.StackerStacking)

	// Stop the belt. Before the fix, refreshView ignored non-"running" events,
	// so the cached view stayed Running and the stacker kept stacking against
	// a stopped belt -- the pile kept growing.
	if err := svc.Stop(id); err != nil {
		t.Fatalf("stop: %v", err)
	}
	waitFor(t, link, id, model.StackerIdle)

	if err := rec.Close(); err != nil {
		t.Fatalf("close recorder: %v", err)
	}
}
