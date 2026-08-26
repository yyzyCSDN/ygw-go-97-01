package trip

import (
	"sync"

	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
)

type EmStop struct {
	bus    *event.Bus
	mu     sync.Mutex
	states map[string]model.TripState
}

func NewEmStop(bus *event.Bus) *EmStop {
	return &EmStop{bus: bus, states: make(map[string]model.TripState)}
}

func (e *EmStop) Watch() {
	e.bus.Subscribe(event.KindSensorReport, func(ev event.Event) {
		kind := model.ParseSensorKind(ev.Action)
		if kind == model.SensorMisaligned || kind == model.SensorTearing {
			_ = e.Trigger(ev.BeltID, ev.SensorID, kind)
		}
	})
}

func (e *EmStop) Trigger(beltID string, sensorID string, kind model.SensorKind) error {
	e.mu.Lock()
	e.states[beltID] = model.TripTripped
	e.mu.Unlock()
	e.bus.Publish(event.Event{
		Kind:     event.KindTripTrigger,
		BeltID:   beltID,
		SensorID: sensorID,
		Action:   "tripped",
		Detail:   kind.String(),
	})
	return nil
}
