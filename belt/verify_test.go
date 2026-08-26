package belt_test

import (
	"sync"
	"testing"
	"time"

	"coalconveyor/internal/belt"
	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
	"coalconveyor/internal/seq"
)

type normalDriver struct{}

func (normalDriver) Start(string) error {
	return nil
}

func (normalDriver) Stop(string) error {
	return nil
}

func (normalDriver) Healthy(string) bool {
	return true
}

func TestSensorStateConcurrentNoOverwrite(t *testing.T) {
	bus := event.NewBus(64)
	bus.Start()
	defer bus.Stop()
	store := belt.NewMemStore([]string{"b1"})
	svc := belt.NewService(store, bus, normalDriver{}, 50*time.Millisecond)
	d := seq.NewDispatcher(svc, bus, 50*time.Millisecond)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_ = svc.ApplySensor("b1", "sA", model.SensorMisaligned)
	}()
	go func() {
		defer wg.Done()
		_ = svc.ApplySensor("b1", "sB", model.SensorNormal)
	}()
	wg.Wait()
	if n := d.SensorCount(); n != 2 {
		t.Fatalf("sensor table lost reports: count=%d want 2", n)
	}
	rep, ok := d.SensorLookup("sA")
	if !ok {
		t.Fatalf("sensor sA report missing")
	}
	if rep.Kind != model.SensorMisaligned {
		t.Fatalf("sensor sA misaligned state lost: %s", rep.Kind)
	}
}
