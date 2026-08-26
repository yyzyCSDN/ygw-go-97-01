package seq_test

import (
	"errors"
	"testing"
	"time"

	"coalconveyor/internal/belt"
	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
	"coalconveyor/internal/seq"
)

type failMidDriver struct {
	bad string
}

func (d failMidDriver) Start(id string) error {
	if id == d.bad {
		return errors.New("start rejected")
	}
	return nil
}

func (failMidDriver) Stop(string) error {
	return nil
}

func (failMidDriver) Healthy(string) bool {
	return true
}

func TestSeqDispatchAtomic(t *testing.T) {
	bus := event.NewBus(32)
	bus.Start()
	defer bus.Stop()
	store := belt.NewMemStore([]string{"b1", "b2", "b3"})
	svc := belt.NewService(store, bus, failMidDriver{bad: "b2"}, 50*time.Millisecond)
	d := seq.NewDispatcher(svc, bus, 50*time.Millisecond)
	plan := &seq.Plan{Line: []string{"b1", "b2", "b3"}, Order: []string{"b3", "b2", "b1"}}
	if err := d.Dispatch(plan); err == nil {
		t.Fatalf("dispatch succeeded although b2 failed mid-sequence")
	}
	st, err := svc.Status("b3")
	if err != nil {
		t.Fatal(err)
	}
	if st.State != model.BeltIdle {
		t.Fatalf("partial sequence remained after failure: b3=%s", st.State)
	}
}
