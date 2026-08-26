package belt_test

import (
	"testing"
	"time"

	"coalconveyor/internal/belt"
	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
	"coalconveyor/internal/seq"
)

type stuckDriver struct{}

func (stuckDriver) Start(string) error {
	select {}
}

func (stuckDriver) Stop(string) error {
	return nil
}

func (stuckDriver) Healthy(string) bool {
	return true
}

func TestDownstreamConfirmTimeoutNotSuccess(t *testing.T) {
	bus := event.NewBus(32)
	bus.Start()
	defer bus.Stop()
	store := belt.NewMemStore([]string{"b1", "b2"})
	svc := belt.NewService(store, bus, stuckDriver{}, 40*time.Millisecond)
	d := seq.NewDispatcher(svc, bus, 40*time.Millisecond)
	plan := &seq.Plan{Line: []string{"b1", "b2"}, Order: []string{"b2", "b1"}}
	if err := d.Dispatch(plan); err == nil {
		t.Fatalf("dispatch continued after downstream confirm timeout")
	}
	st, err := svc.Status("b1")
	if err != nil {
		t.Fatal(err)
	}
	if st.State != model.BeltIdle {
		t.Fatalf("upstream belt started although downstream never confirmed")
	}
}
