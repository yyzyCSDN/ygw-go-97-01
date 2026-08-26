package alarm

import (
	"fmt"
	"time"

	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
)

func (m *Manager) Evaluate(beltID string, kind string, message string) error {
	severity := model.SeverityWarning
	if kind == "tripped" {
		severity = model.SeverityCritical
	}
	m.mu.Lock()
	m.next++
	rec := model.AlarmRecord{
		ID:       fmt.Sprintf("ALM-%04d", m.next),
		BeltID:   beltID,
		Kind:     kind,
		Severity: severity,
		Message:  message,
		At:       time.Now().Unix(),
	}
	m.alarms = append(m.alarms, rec)
	line := append([]string(nil), m.line...)
	m.mu.Unlock()
	if err := m.records.Append(model.RunRecord{
		BeltID: beltID,
		Action: "alarm",
		Detail: kind + ": " + message,
	}); err != nil {
		return err
	}
	if kind == "tripped" && len(line) > 0 {
		if err := m.dispatcher.EmergencyStop(line); err != nil {
			return err
		}
	}
	m.bus.Publish(event.Event{Kind: event.KindAlarmRaised, BeltID: beltID, Action: kind, Detail: message})
	return nil
}
