package seq_test

import (
	"sync"
	"testing"
	"time"

	"coalconveyor/internal/belt"
	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
	"coalconveyor/internal/seq"
)

// recordingDriver records, at the moment each Start(id) is invoked, a snapshot
// of every belt's state. This lets us assert whether the previous level
// (上一级) was already running (就绪) when the current level (本级) is released.
type recordingDriver struct {
	mu       sync.Mutex
	delay    time.Duration
	fail     map[string]error
	snapshot func() []model.BeltStatus
	records  []driverStartRecord
}

type driverStartRecord struct {
	startedID string
	states    map[string]model.BeltState
}

func (d *recordingDriver) Start(id string) error {
	states := make(map[string]model.BeltState)
	if d.snapshot != nil {
		for _, st := range d.snapshot() {
			states[st.ID] = st.State
		}
	}
	d.mu.Lock()
	d.records = append(d.records, driverStartRecord{startedID: id, states: states})
	fail := d.fail[id]
	delay := d.delay
	d.mu.Unlock()
	if delay > 0 {
		time.Sleep(delay)
	}
	if fail != nil {
		return fail
	}
	return nil
}

func (d *recordingDriver) Stop(id string) error    { return nil }
func (d *recordingDriver) Healthy(id string) bool { return true }

func (d *recordingDriver) snapshotStates() []driverStartRecord {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]driverStartRecord, len(d.records))
	copy(out, d.records)
	return out
}

func newFixture(t *testing.T, driver belt.Driver, startTimeout, confirmTimeout time.Duration) (*seq.Dispatcher, *belt.Service, *event.Bus) {
	t.Helper()
	store := belt.NewMemStore([]string{"b1", "b2", "b3"})
	bus := event.NewBus(128)
	bus.Start()
	t.Cleanup(bus.Stop)
	svc := belt.NewService(store, bus, driver, startTimeout)
	dispatch := seq.NewDispatcher(svc, bus, confirmTimeout)
	return dispatch, svc, bus
}

// slowDriver never returns from Start for the gating belt, simulating a belt
// that hangs (上一级未就绪). It records whether Start was ever called for
// downstream belts (本级) while the previous level is still starting.
type slowDriver struct {
	mu       sync.Mutex
	delay    time.Duration
	blocking map[string]bool // belts whose Start should block until unblockCh
	unblock  chan struct{}
	snapshot func() []model.BeltStatus
	records  []driverStartRecord
}

func (d *slowDriver) Start(id string) error {
	states := make(map[string]model.BeltState)
	if d.snapshot != nil {
		for _, st := range d.snapshot() {
			states[st.ID] = st.State
		}
	}
	d.mu.Lock()
	d.records = append(d.records, driverStartRecord{startedID: id, states: states})
	block := d.blocking[id]
	d.mu.Unlock()
	if delay := d.delay; delay > 0 {
		time.Sleep(delay)
	}
	if block {
		<-d.unblock // never returns until test unblocks
		return nil
	}
	return nil
}

func (d *slowDriver) Stop(id string) error    { return nil }
func (d *slowDriver) Healthy(id string) bool { return true }

func (d *slowDriver) snapshotStates() []driverStartRecord {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]driverStartRecord, len(d.records))
	copy(out, d.records)
	return out
}

// TestDispatchGatesWhilePreviousStarting asserts the exact bug scenario:
// while the previous level (上一级) is still in starting (not yet 就绪/running),
// the current level (本级) must NOT be released.
func TestDispatchGatesWhilePreviousStarting(t *testing.T) {
	unblock := make(chan struct{})
	t.Cleanup(func() { close(unblock) })
	drv := &slowDriver{delay: 30 * time.Millisecond, blocking: map[string]bool{"b3": true}, unblock: unblock}
	dispatch, svc, _ := newFixture(t, drv, 5*time.Second, 2*time.Second)
	drv.snapshot = func() []model.BeltStatus { return svc.List() }

	plan := &seq.Plan{Line: []string{"b1", "b2", "b3"}, Order: []string{"b3", "b2", "b1"}}
	doneCh := make(chan error, 1)
	go func() { doneCh <- dispatch.Dispatch(plan) }()

	// b3's Start blocks. While b3 is still "starting" (未就绪), b2 (本级) must
	// not have been released. Give it a moment to misbehave.
	time.Sleep(200 * time.Millisecond)
	recs := drv.snapshotStates()
	t.Logf("starts observed while b3 blocked: %d %+v", len(recs), recs)
	if len(recs) > 1 {
		t.Fatalf("上一级 b3 未就绪仍处于 starting，但本级 b2 已被放行：got %d starts %+v", len(recs), recs)
	}
	_ = doneCh
}

// TestDispatchFailsFastWhenPreviousLevelNeverReady asserts that when the
// previous level cannot reach running (driver error or timeout), dispatch
// aborts instead of carrying on to release the next level.
func TestDispatchFailsFastWhenPreviousLevelNeverReady(t *testing.T) {
	drv := &recordingDriver{delay: 30 * time.Millisecond, fail: map[string]error{"b3": errDriverFail}}
	dispatch, svc, _ := newFixture(t, drv, 100*time.Millisecond, 200*time.Millisecond)
	drv.snapshot = func() []model.BeltStatus { return svc.List() }

	plan := &seq.Plan{Line: []string{"b1", "b2", "b3"}, Order: []string{"b3", "b2", "b1"}}
	err := dispatch.Dispatch(plan)
	if err == nil {
		t.Fatal("want dispatch error when 上一级 never reaches running, got nil")
	}
	recs := drv.snapshotStates()
	t.Logf("starts observed: %d %+v", len(recs), recs)
	if len(recs) != 1 {
		t.Errorf("want only b3 attempted (b2/b1 must not be released), got %d starts: %+v", len(recs), recs)
	}
}

// TestDispatchGatesOnPreviousReady asserts the core invariant of reverse-flow
// startup: a belt is only released (Start called) after its downstream
// neighbour (上一级, started earlier in the order) has reached running.
func TestDispatchGatesOnPreviousReady(t *testing.T) {
	drv := &recordingDriver{delay: 30 * time.Millisecond}
	dispatch, svc, _ := newFixture(t, drv, 5*time.Second, 2*time.Second)
	drv.snapshot = func() []model.BeltStatus { return svc.List() }

	plan := &seq.Plan{Line: []string{"b1", "b2", "b3"}, Order: []string{"b3", "b2", "b1"}}
	if err := dispatch.Dispatch(plan); err != nil {
		t.Fatalf("dispatch: %v", err)
	}

	recs := drv.snapshotStates()
	if len(recs) != 3 {
		t.Fatalf("want 3 starts, got %d", len(recs))
	}
	if recs[1].states["b3"] != model.BeltRunning {
		t.Errorf("at Start(b2): b3 (上一级) state=%s, want running", recs[1].states["b3"])
	}
	if recs[2].states["b2"] != model.BeltRunning {
		t.Errorf("at Start(b1): b2 (上一级) state=%s, want running", recs[2].states["b2"])
	}
}

// TestDispatchDoesNotReleaseWhenPreviousNeverReady asserts that if the previous
// level fails to reach running, the current level must not be released at all.
func TestDispatchDoesNotReleaseWhenPreviousNeverReady(t *testing.T) {
	drv := &recordingDriver{delay: 30 * time.Millisecond, fail: map[string]error{"b3": errDriverFail}}
	dispatch, svc, _ := newFixture(t, drv, 5*time.Second, 2*time.Second)
	drv.snapshot = func() []model.BeltStatus { return svc.List() }

	plan := &seq.Plan{Line: []string{"b1", "b2", "b3"}, Order: []string{"b3", "b2", "b1"}}
	err := dispatch.Dispatch(plan)
	if err == nil {
		t.Fatal("want dispatch error, got nil")
	}
	recs := drv.snapshotStates()
	if len(recs) != 1 {
		t.Errorf("want only b3 attempted (b2/b1 must not be released), got %d starts: %+v", len(recs), recs)
	}
}

var errDriverFail = driverErr("driver start failed")

type driverErr string

func (e driverErr) Error() string { return string(e) }

// TestDispatchNeverReleasesCurrentBeforePreviousReady pins the core invariant
// of reverse-flow startup directly: at the moment Start(本级) is invoked, the
// previous level (上一级) must already be running (就绪). This holds regardless
// of driver timing, because the dispatcher now gates on previous readiness
// before releasing each level.
func TestDispatchNeverReleasesCurrentBeforePreviousReady(t *testing.T) {
	drv := &recordingDriver{delay: 30 * time.Millisecond}
	dispatch, svc, _ := newFixture(t, drv, 5*time.Second, 2*time.Second)
	drv.snapshot = func() []model.BeltStatus { return svc.List() }

	plan := &seq.Plan{Line: []string{"b1", "b2", "b3"}, Order: []string{"b3", "b2", "b1"}}
	if err := dispatch.Dispatch(plan); err != nil {
		t.Fatalf("dispatch: %v", err)
	}

	recs := drv.snapshotStates()
	if len(recs) != 3 {
		t.Fatalf("want 3 starts, got %d", len(recs))
	}
	// At Start(b2): b3 (上一级) must already be running.
	if recs[1].states["b3"] != model.BeltRunning {
		t.Fatalf("上一级 b3 未就绪(state=%s)即放行本级 b2", recs[1].states["b3"])
	}
	// At Start(b1): b2 (上一级) must already be running.
	if recs[2].states["b2"] != model.BeltRunning {
		t.Fatalf("上一级 b2 未就绪(state=%s)即放行本级 b1", recs[2].states["b2"])
	}
}

// TestDispatchRejectsNonReverseOrder asserts that a non-reverse-flow start
// order is rejected at validation time, so a forward-flow start (which would
// release a belt before its downstream neighbour is ready) can never run.
func TestDispatchRejectsNonReverseOrder(t *testing.T) {
	drv := &recordingDriver{delay: 30 * time.Millisecond}
	dispatch, svc, _ := newFixture(t, drv, 5*time.Second, 2*time.Second)
	drv.snapshot = func() []model.BeltStatus { return svc.List() }

	// Order b1,b2,b3 is forward flow, not reverse flow of line b1,b2,b3.
	plan := &seq.Plan{Line: []string{"b1", "b2", "b3"}, Order: []string{"b1", "b2", "b3"}}
	err := dispatch.Dispatch(plan)
	if err == nil {
		t.Fatal("want error for non-reverse-flow order, got nil")
	}
	if len(drv.snapshotStates()) != 0 {
		t.Fatalf("no belt should be released for invalid order, got %+v", drv.snapshotStates())
	}
	_ = svc
}

