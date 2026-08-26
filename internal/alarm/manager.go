package alarm

import (
	"sync"

	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
	"coalconveyor/internal/record"
	"coalconveyor/internal/seq"
)

type Manager struct {
	bus        *event.Bus
	dispatcher *seq.Dispatcher
	records    *record.Recorder
	mu         sync.Mutex
	alarms     []model.AlarmRecord
	line       []string
	next       int
}

func NewManager(bus *event.Bus, dispatcher *seq.Dispatcher, records *record.Recorder) *Manager {
	return &Manager{
		bus:        bus,
		dispatcher: dispatcher,
		records:    records,
	}
}

func (m *Manager) Watch() {
	m.bus.Subscribe(event.KindTripTrigger, func(ev event.Event) {
		source := ev.SensorID
		if rep, ok := m.dispatcher.SensorLookup(ev.SensorID); ok {
			source = rep.SensorID + ":" + rep.Kind.String()
		}
		_ = m.Evaluate(ev.BeltID, ev.Action, "sensor "+ev.Detail+" at "+source)
	})
	m.bus.Subscribe(event.KindTripReset, func(ev event.Event) {
		_ = m.Evaluate(ev.BeltID, "reset", "trip reset")
	})
}

func (m *Manager) SetLine(ids []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.line = append([]string(nil), ids...)
}
