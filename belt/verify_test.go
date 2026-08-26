package belt_test

import (
	"testing"
	"time"

	"coalconveyor/internal/belt"
	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
	"coalconveyor/internal/seq"
)

type neverAckDriver struct{}

func (neverAckDriver) Start(string) error {
	select {}
}

func (neverAckDriver) Stop(string) error {
	return nil
}

func (neverAckDriver) Healthy(string) bool {
	return true
}

func TestBeltStartWaitCancelledOnTimeout(t *testing.T) {
	bus := event.NewBus(32)
	bus.Start()
	defer bus.Stop()
	store := belt.NewMemStore([]string{"b1"})
	svc := belt.NewService(store, bus, neverAckDriver{}, 40*time.Millisecond)
	d := seq.NewDispatcher(svc, bus, 40*time.Millisecond)
	plan := &seq.Plan{Line: []string{"b1"}, Order: []string{"b1"}}
	if err := d.Dispatch(plan); err == nil {
		t.Fatalf("dispatch succeeded despite start timeout")
	}
	st, err := svc.Status("b1")
	if err != nil {
		t.Fatal(err)
	}
	if st.State != model.BeltIdle {
		t.Fatalf("belt stuck in %s after start timeout", st.State)
	}
	if d.State() != model.SeqIdle {
		t.Fatalf("sequence stuck in %s after start timeout", d.State())
	}
}
