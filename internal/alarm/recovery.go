package alarm

func (m *Manager) Recover(ids []string) error {
	keep := make(map[string]bool, len(ids))
	for _, id := range ids {
		keep[id] = true
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	kept := m.alarms[:0]
	for _, rec := range m.alarms {
		if rec.Kind == "tripped" && keep[rec.BeltID] {
			continue
		}
		kept = append(kept, rec)
	}
	m.alarms = kept
	return nil
}
