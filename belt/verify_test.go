package belt_test

import (
	"errors"
	"testing"
	"time"

	"coalconveyor/internal/belt"
	"coalconveyor/internal/event"
	"coalconveyor/internal/seq"
)

type failStopDriver struct {
	bad string
}

func (d failStopDriver) Start(string) error {
	return nil
}

func (d failStopDriver) Stop(id string) error {
	if id == d.bad {
		return errors.New("stop rejected")
	}
	return nil
}

func (d failStopDriver) Healthy(string) bool {
	return true
}

func TestEmergencyStopFailureNotShownAsSuccess(t *testing.T) {
	bus := event.NewBus(32)
	bus.Start()
	defer bus.Stop()
	store := belt.NewMemStore([]string{"b1", "b2"})
	svc := belt.NewService(store, bus, failStopDriver{bad: "b2"}, 50*time.Millisecond)
	d := seq.NewDispatcher(svc, bus, 50*time.Millisecond)
	err := d.EmergencyStop([]string{"b1", "b2"})
	if err == nil {
		t.Fatalf("emergency stop reported success although b2 failed to stop")
	}
	if d.Stopped() {
		t.Fatalf("line marked as stopped although a belt failed to stop")
	}
	st, err := svc.Status("b2")
	if err != nil {
		t.Fatal(err)
	}
	if st.Tripped {
		t.Fatalf("b2 marked tripped although its stop action failed")
	}
}
