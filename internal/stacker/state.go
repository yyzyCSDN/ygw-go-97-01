package stacker

import "coalconveyor/internal/model"

func (l *Linkage) Snapshot() map[string]model.StackerState {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make(map[string]model.StackerState, len(l.states))
	for id, st := range l.states {
		out[id] = st
	}
	return out
}
