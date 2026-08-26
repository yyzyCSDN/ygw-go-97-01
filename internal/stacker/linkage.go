package stacker

import (
	"sync"

	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
	"coalconveyor/internal/record"
)

type BeltView interface {
	Latest(id string) (model.BeltStatus, bool)
}

type Linkage struct {
	bus     *event.Bus
	view    BeltView
	records *record.Recorder
	mu      sync.Mutex
	states  map[string]model.StackerState
}

func NewLinkage(bus *event.Bus, view BeltView, records *record.Recorder) *Linkage {
	l := &Linkage{
		bus:     bus,
		view:    view,
		records: records,
		states:  make(map[string]model.StackerState),
	}
	bus.Subscribe(event.KindBeltState, func(ev event.Event) {
		_ = l.FollowBelt(ev.BeltID)
	})
	return l
}
