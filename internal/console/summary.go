package console

import (
	"fmt"
	"sync"

	"coalconveyor/internal/alarm"
	"coalconveyor/internal/belt"
	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
	"coalconveyor/internal/record"
	"coalconveyor/internal/seq"
	"coalconveyor/internal/stacker"
	"coalconveyor/internal/trip"
)

type Console struct {
	belts    *belt.Service
	planner  *seq.Planner
	dispatch *seq.Dispatcher
	trip     *trip.EmStop
	stacker  *stacker.Linkage
	alarms   *alarm.Manager
	records  *record.Recorder
	bus      *event.Bus
	mu       sync.Mutex
	recent   []string
	counts   map[string]int
}

func NewConsole(
	belts *belt.Service,
	planner *seq.Planner,
	dispatch *seq.Dispatcher,
	trip *trip.EmStop,
	stacker *stacker.Linkage,
	alarms *alarm.Manager,
	records *record.Recorder,
	bus *event.Bus,
) *Console {
	c := &Console{
		belts:    belts,
		planner:  planner,
		dispatch: dispatch,
		trip:     trip,
		stacker:  stacker,
		alarms:   alarms,
		records:  records,
		bus:      bus,
		counts:   make(map[string]int),
	}
	bus.SubscribeAll(func(ev event.Event) {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.recent = append(c.recent, fmt.Sprintf("%s|%s|%s|%s", ev.Kind, ev.BeltID, ev.Action, ev.Detail))
		c.counts[ev.Kind]++
		if len(c.recent) > 200 {
			c.recent = c.recent[len(c.recent)-200:]
		}
	})
	return c
}

func (c *Console) Summary() model.ConsoleSummary {
	tripStates := make(map[string]string)
	for _, st := range c.belts.List() {
		tripStates[st.ID] = c.trip.State(st.ID).String()
	}
	return model.ConsoleSummary{
		Belts:             c.belts.List(),
		Healthy:           c.belts.Health(),
		LineState:         c.dispatch.State().String(),
		LineStopped:       c.dispatch.Stopped(),
		LastOrder:         c.dispatch.LastOrder(),
		TripState:         c.trip.LineState().String(),
		TripStates:        tripStates,
		Stackers:          c.stacker.Snapshot(),
		SensorCount:       c.dispatch.SensorCount(),
		AlarmCount:        c.alarms.Count(),
		CriticalAlarms:    c.alarms.CriticalCount(),
		RecordCount:       c.records.Count(),
		RecordSeq:         c.records.Seq(),
		OpenRecordHandles: c.records.OpenCount(),
		EventCounts:       c.eventCounts(),
		PendingEvents:     c.bus.Len(),
		RecentEvents:      c.RecentEvents(20),
	}
}

func (c *Console) eventCounts() map[string]int {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]int, len(c.counts))
	for kind, count := range c.counts {
		out[kind] = count
	}
	return out
}

func (c *Console) RecentEvents(limit int) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if limit <= 0 || limit > len(c.recent) {
		limit = len(c.recent)
	}
	out := make([]string, limit)
	copy(out, c.recent[len(c.recent)-limit:])
	return out
}

func (c *Console) Alarms() []model.AlarmRecord {
	return c.alarms.List()
}

func (c *Console) Records(limit int) []model.RunRecord {
	return c.records.List(limit)
}
