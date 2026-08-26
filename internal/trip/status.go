package trip

import "coalconveyor/internal/model"

func (e *EmStop) State(beltID string) model.TripState {
	e.mu.Lock()
	defer e.mu.Unlock()
	if st, ok := e.states[beltID]; ok {
		return st
	}
	return model.TripArmed
}

func (e *EmStop) LineState() model.TripState {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, st := range e.states {
		if st == model.TripTripped {
			return model.TripTripped
		}
	}
	return model.TripArmed
}
