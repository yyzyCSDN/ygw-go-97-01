package belt

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
)

type Driver interface {
	Start(id string) error
	Stop(id string) error
	Healthy(id string) bool
}

type SensorSink interface {
	Record(model.SensorReport) error
}

type Service struct {
	store        Store
	bus          *event.Bus
	driver       Driver
	startTimeout time.Duration
	sink         SensorSink
	mu           sync.Mutex
	starts       map[string]chan struct{}
}

func NewService(store Store, bus *event.Bus, driver Driver, startTimeout time.Duration) *Service {
	return &Service{
		store:        store,
		bus:          bus,
		driver:       driver,
		startTimeout: startTimeout,
	}
}

func (s *Service) SetSensorSink(sink SensorSink) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sink = sink
}

func (s *Service) ApplySensor(id string, sensorID string, kind model.SensorKind) error {
	st, ok := s.store.Get(id)
	if !ok {
		return model.BeltNotFound(id)
	}
	rep := model.SensorReport{
		BeltID:   id,
		SensorID: sensorID,
		Kind:     kind,
		At:       time.Now().Unix(),
	}
	s.mu.Lock()
	sink := s.sink
	s.mu.Unlock()
	if sink != nil {
		if err := sink.Record(rep); err != nil {
			return fmt.Errorf("record sensor %s on belt %s: %w", sensorID, id, err)
		}
	}
	s.bus.Publish(event.Event{
		Kind:     event.KindSensorReport,
		BeltID:   id,
		SensorID: sensorID,
		Action:   kind.String(),
		Seq:      st.Seq,
	})
	return nil
}

func (s *Service) SetLocal(id string, local bool) error {
	st, ok := s.store.Get(id)
	if !ok {
		return model.BeltNotFound(id)
	}
	if st.Local == local {
		return nil
	}
	if err := s.store.Update(id, func(cur *model.BeltStatus) error {
		cur.Local = local
		cur.Seq++
		return nil
	}); err != nil {
		return err
	}
	action := "remote"
	if local {
		action = "local"
	}
	// Persist the mode to the store and broadcast the new status so the
	// dispatcher's views and the console summary reflect it. While local
	// (field) control is in effect the automatic interlock (AutoStop)
	// yields to the field operator and does not issue a stop.
	s.publishState(id, action)
	s.bus.Publish(event.Event{Kind: event.KindLocalChange, BeltID: id, Action: action})
	return nil
}

func (s *Service) CanStart(id string) error {
	st, ok := s.store.Get(id)
	if !ok {
		return model.BeltNotFound(id)
	}
	if st.Tripped {
		return model.BeltTripped(id)
	}
	if st.State != model.BeltIdle {
		return model.BeltBusy(id, st.State)
	}
	if !s.driver.Healthy(id) {
		return fmt.Errorf("belt %s driver unhealthy", id)
	}
	return nil
}

func (s *Service) Startable(ids []string) error {
	var problems []string
	for _, id := range ids {
		if err := s.CanStart(id); err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", id, err))
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("start preflight failed for %d belts: %s", len(problems), strings.Join(problems, "; "))
	}
	return nil
}

func (s *Service) Start(id string) error {
	if err := s.CanStart(id); err != nil {
		return err
	}
	if err := s.store.Update(id, func(cur *model.BeltStatus) error {
		cur.State = model.BeltStarting
		cur.Speed = 0
		return nil
	}); err != nil {
		return err
	}
	s.publishState(id, "starting")
	ack := make(chan error, 1)
	cancel := make(chan struct{})
	s.registerStart(id, cancel)
	go func() {
		select {
		case ack <- s.driver.Start(id):
		case <-cancel:
		}
	}()
	select {
	case err := <-ack:
		s.unregisterStart(id)
		if err != nil {
			s.revertToIdle(id)
			s.publishState(id, "start_failed")
			return fmt.Errorf("start belt %s: %w", id, err)
		}
	case <-time.After(s.startTimeout):
		s.unregisterStart(id)
		close(cancel)
		s.revertToIdle(id)
		st, _ := s.store.Get(id)
		s.bus.Publish(event.Event{
			Kind:   event.KindBeltState,
			BeltID: id,
			Action: "start_timeout",
			Seq:    st.Seq,
			Status: st.Clone(),
		})
		return fmt.Errorf("start belt %s: ready confirm timeout", id)
	}
	if err := s.store.Update(id, func(cur *model.BeltStatus) error {
		cur.State = model.BeltRunning
		cur.Speed = 100
		cur.Seq++
		return nil
	}); err != nil {
		return err
	}
	s.publishState(id, "running")
	return nil
}

func (s *Service) registerStart(id string, cancel chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.starts == nil {
		s.starts = make(map[string]chan struct{})
	}
	s.starts[id] = cancel
}

func (s *Service) unregisterStart(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.starts, id)
}

func (s *Service) revertToIdle(id string) {
	_ = s.store.Update(id, func(cur *model.BeltStatus) error {
		cur.State = model.BeltIdle
		cur.Speed = 0
		return nil
	})
}

func (s *Service) Stop(id string) error {
	st, ok := s.store.Get(id)
	if !ok {
		return model.BeltNotFound(id)
	}
	if st.State != model.BeltRunning && st.State != model.BeltStarting {
		return nil
	}
	if err := s.store.Update(id, func(cur *model.BeltStatus) error {
		cur.State = model.BeltStopping
		return nil
	}); err != nil {
		return err
	}
	s.publishState(id, "stopping")
	if err := s.driver.Stop(id); err != nil {
		_ = s.store.Update(id, func(cur *model.BeltStatus) error {
			cur.State = model.BeltRunning
			return nil
		})
		return fmt.Errorf("stop belt %s: %w", id, err)
	}
	if err := s.store.Update(id, func(cur *model.BeltStatus) error {
		cur.State = model.BeltIdle
		cur.Speed = 0
		cur.Seq++
		return nil
	}); err != nil {
		return err
	}
	s.publishState(id, "stopped")
	return nil
}

func (s *Service) EmergencyStop(id string) error {
	st, ok := s.store.Get(id)
	if !ok {
		return model.BeltNotFound(id)
	}
	if st.State == model.BeltStopped && st.Tripped {
		return nil
	}
	if err := s.driver.Stop(id); err != nil {
		return fmt.Errorf("emergency stop belt %s: %w", id, err)
	}
	if err := s.store.Update(id, func(cur *model.BeltStatus) error {
		cur.State = model.BeltStopped
		cur.Tripped = true
		cur.Speed = 0
		cur.Seq++
		return nil
	}); err != nil {
		return err
	}
	s.publishState(id, "stopped")
	return nil
}

func (s *Service) Reset(id string) error {
	st, ok := s.store.Get(id)
	if !ok {
		return model.BeltNotFound(id)
	}
	if !st.Tripped {
		return nil
	}
	if err := s.store.Update(id, func(cur *model.BeltStatus) error {
		cur.Tripped = false
		cur.State = model.BeltIdle
		cur.Speed = 0
		cur.Seq++
		return nil
	}); err != nil {
		return err
	}
	s.publishState(id, "reset")
	return nil
}

func (s *Service) publishState(id string, action string) {
	st, ok := s.store.Get(id)
	if !ok {
		return
	}
	clone := st.Clone()
	s.bus.Publish(event.Event{
		Kind:   event.KindBeltState,
		BeltID: id,
		Action: action,
		Seq:    clone.Seq,
		Status: clone,
	})
}

func (s *Service) Restore(snapshot map[string]model.BeltStatus) error {
	for id, st := range snapshot {
		current, ok := s.store.Get(id)
		if !ok {
			continue
		}
		restored := st.Clone()
		restored.ID = current.ID
		restored.Local = current.Local
		if err := s.store.Update(id, func(cur *model.BeltStatus) error {
			*cur = restored
			return nil
		}); err != nil {
			return err
		}
	}
	return nil
}
