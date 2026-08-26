package stacker

import "coalconveyor/internal/model"

func (l *Linkage) FollowBelt(id string) error {
	st, ok := l.view.Latest(id)
	if !ok {
		return model.BeltNotFound(id)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	next := model.StackerIdle
	switch st.State {
	case model.BeltRunning:
		next = model.StackerStacking
	case model.BeltStarting, model.BeltStopping:
		next = model.StackerMoving
	}
	if l.states[id] == next {
		return nil
	}
	l.states[id] = next
	return l.records.Append(model.RunRecord{
		BeltID: id,
		Action: "stacker",
		Detail: next.String(),
	})
}
