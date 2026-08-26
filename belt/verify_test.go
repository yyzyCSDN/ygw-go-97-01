package belt_test

import (
	"testing"
	"time"

	"coalconveyor/internal/belt"
	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
	"coalconveyor/internal/seq"
)

type quickDriver struct{}

func (quickDriver) Start(string) error {
	return nil
}

func (quickDriver) Stop(string) error {
	return nil
}

func (quickDriver) Healthy(string) bool {
	return true
}

func TestReverseFlowOrderRequiredBeforeStart(t *testing.T) {
	bus := event.NewBus(32)
	bus.Start()
	defer bus.Stop()
	store := belt.NewMemStore([]string{"b1", "b2"})
	svc := belt.NewService(store, bus, quickDriver{}, 50*time.Millisecond)
	d := seq.NewDispatcher(svc, bus, 50*time.Millisecond)
	plan := &seq.Plan{Line: []string{"b1", "b2"}, Order: []string{"b1", "b2"}}
	if err := d.Dispatch(plan); err == nil {
		t.Fatalf("dispatch accepted a forward order plan")
	}
	st, err := svc.Status("b1")
	if err != nil {
		t.Fatal(err)
	}
	if st.State != model.BeltIdle {
		t.Fatalf("b1 started before its downstream belt was ready")
	}
}
