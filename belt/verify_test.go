package belt_test

import (
	"testing"
	"time"

	"coalconveyor/internal/belt"
	"coalconveyor/internal/event"
	"coalconveyor/internal/seq"
)

type tripDriver struct{}

func (tripDriver) Start(string) error {
	return nil
}

func (tripDriver) Stop(string) error {
	return nil
}

func (tripDriver) Healthy(string) bool {
	return true
}

func TestRecoveryRebuildsFromLiveBeltState(t *testing.T) {
	bus := event.NewBus(32)
	bus.Start()
	defer bus.Stop()
	store := belt.NewMemStore([]string{"b1"})
	svc := belt.NewService(store, bus, tripDriver{}, 50*time.Millisecond)
	if err := svc.EmergencyStop("b1"); err != nil {
		t.Fatal(err)
	}
	d := seq.NewDispatcher(svc, bus, 50*time.Millisecond)
	if err := svc.Reset("b1"); err != nil {
		t.Fatal(err)
	}
	if err := d.Rebuild(); err != nil {
		t.Fatal(err)
	}
	st, err := svc.Status("b1")
	if err != nil {
		t.Fatal(err)
	}
	if st.Tripped {
		t.Fatalf("recovery regressed a reset belt back to tripped")
	}
}
