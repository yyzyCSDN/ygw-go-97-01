package belt_test

import (
	"testing"
	"time"

	"coalconveyor/internal/belt"
	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
	"coalconveyor/internal/seq"
)

type readyDriver struct{}

func (readyDriver) Start(string) error {
	return nil
}

func (readyDriver) Stop(string) error {
	return nil
}

func (readyDriver) Healthy(string) bool {
	return true
}

func TestLocalBeltStartStopsAutoStop(t *testing.T) {
	bus := event.NewBus(32)
	bus.Start()
	defer bus.Stop()
	store := belt.NewMemStore([]string{"b1"})
	svc := belt.NewService(store, bus, readyDriver{}, 50*time.Millisecond)
	d := seq.NewDispatcher(svc, bus, 50*time.Millisecond)
	if err := svc.SetLocal("b1", true); err != nil {
		t.Fatal(err)
	}
	if err := svc.Start("b1"); err != nil {
		t.Fatal(err)
	}
	if err := d.AutoStop([]string{"b1"}); err != nil {
		t.Fatal(err)
	}
	st, err := svc.Status("b1")
	if err != nil {
		t.Fatal(err)
	}
	if st.State != model.BeltRunning {
		t.Fatalf("auto stop overrode a locally started belt")
	}
}
