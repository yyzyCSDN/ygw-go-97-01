package trip

import (
	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
)

func (e *EmStop) Reset(beltID string) error {
	e.mu.Lock()
	e.states[beltID] = model.TripReset
	e.mu.Unlock()
	e.bus.Publish(event.Event{Kind: event.KindTripReset, BeltID: beltID, Action: "reset"})
	return nil
}

func (e *EmStop) ResetAll(ids []string) error {
	for _, id := range ids {
		if err := e.Reset(id); err != nil {
			return err
		}
	}
	return nil
}
