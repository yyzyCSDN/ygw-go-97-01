package belt_test

import (
	"testing"
	"time"

	"coalconveyor/internal/belt"
	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
	"coalconveyor/internal/record"
	"coalconveyor/internal/seq"
	"coalconveyor/internal/stacker"
)

type okDriver struct{}

func (okDriver) Start(string) error {
	return nil
}

func (okDriver) Stop(string) error {
	return nil
}

func (okDriver) Healthy(string) bool {
	return true
}

func waitBeltState(t *testing.T, view interface {
	Latest(id string) (model.BeltStatus, bool)
}, id string, want model.BeltState) {
	t.Helper()
	deadline := time.Now().Add(800 * time.Millisecond)
	for time.Now().Before(deadline) {
		st, ok := view.Latest(id)
		if ok && st.State == want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("view for %s did not reach %s", id, want)
}

func TestStackerUsesFreshBeltState(t *testing.T) {
	bus := event.NewBus(32)
	bus.Start()
	defer bus.Stop()
	store := belt.NewMemStore([]string{"b1"})
	svc := belt.NewService(store, bus, okDriver{}, 50*time.Millisecond)
	rec, err := record.NewRecorder(t.TempDir(), 10, bus)
	if err != nil {
		t.Fatal(err)
	}
	defer rec.Close()
	d := seq.NewDispatcher(svc, bus, 50*time.Millisecond)
	lk := stacker.NewLinkage(bus, d, rec)
	if err := svc.Start("b1"); err != nil {
		t.Fatal(err)
	}
	waitBeltState(t, d, "b1", model.BeltRunning)
	if err := svc.Stop("b1"); err != nil {
		t.Fatal(err)
	}
	waitBeltState(t, d, "b1", model.BeltIdle)
	if st := lk.Snapshot()["b1"]; st == model.StackerStacking {
		t.Fatalf("stacker keeps stacking after belt stopped")
	}
}
