package alarm

import "coalconveyor/internal/model"

func (m *Manager) List() []model.AlarmRecord {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.AlarmRecord, len(m.alarms))
	copy(out, m.alarms)
	return out
}

func (m *Manager) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.alarms)
}

func (m *Manager) CriticalCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, rec := range m.alarms {
		if rec.Severity == model.SeverityCritical {
			count++
		}
	}
	return count
}
