package seq

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"coalconveyor/internal/belt"
	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
)

type Dispatcher struct {
	belts          *belt.Service
	bus            *event.Bus
	confirmTimeout time.Duration
	mu             sync.Mutex
	state          model.SeqState
	stoppedLine    bool
	line           []string
	bootSnapshot   map[string]model.BeltStatus
	views          map[string]model.BeltStatus
	sensors        *SensorTable
}

func NewDispatcher(belts *belt.Service, bus *event.Bus, confirmTimeout time.Duration) *Dispatcher {
	d := &Dispatcher{
		belts:          belts,
		bus:            bus,
		confirmTimeout: confirmTimeout,
		views:          make(map[string]model.BeltStatus),
		sensors:        NewSensorTable(),
	}
	d.bootSnapshot = belts.Snapshot()
	for id, st := range d.bootSnapshot {
		d.views[id] = st.Clone()
	}
	belts.SetSensorSink(d.sensors)
	bus.Subscribe(event.KindSensorReport, func(ev event.Event) {
		_ = d.RecordSensor(model.SensorReport{
			BeltID:   ev.BeltID,
			SensorID: ev.SensorID,
			Kind:     model.ParseSensorKind(ev.Action),
			At:       time.Now().Unix(),
		})
	})
	bus.Subscribe(event.KindBeltState, func(ev event.Event) {
		d.refreshView(ev)
	})
	return d
}

func (d *Dispatcher) refreshView(ev event.Event) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if ev.BeltID == "" {
		for _, st := range d.belts.List() {
			d.views[st.ID] = st.Clone()
		}
		return
	}
	current, ok := d.views[ev.BeltID]
	if ok && ev.Seq < current.Seq {
		return
	}
	if ev.Status.ID != "" {
		d.views[ev.BeltID] = ev.Status.Clone()
		return
	}
	if st, err := d.belts.Status(ev.BeltID); err == nil {
		d.views[ev.BeltID] = st.Clone()
	}
}

func (d *Dispatcher) Latest(id string) (model.BeltStatus, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	st, ok := d.views[id]
	if !ok {
		return model.BeltStatus{}, false
	}
	return st.Clone(), true
}

func (d *Dispatcher) Dispatch(plan *Plan) error {
	if plan == nil {
		return fmt.Errorf("nil plan")
	}
	if err := d.validateOrder(plan); err != nil {
		return err
	}
	if err := d.belts.Startable(plan.Order); err != nil {
		return err
	}
	d.mu.Lock()
	if d.state == model.SeqStageRun || d.state == model.SeqAllRun {
		d.mu.Unlock()
		return fmt.Errorf("sequence already active")
	}
	d.line = append([]string(nil), plan.Order...)
	d.stoppedLine = false
	d.state = model.SeqStageWait
	d.mu.Unlock()
	d.bus.Publish(event.Event{Kind: event.KindSeqDispatch, Action: "start", Detail: strings.Join(plan.Order, ",")})
	var started []string
	for i, id := range plan.Order {
		// 逆料流逐级就绪：放行本级之前，上一级（order 中先启动的下游邻接）
		// 必须已经达到 running（就绪）。上一级未就绪时严禁放行本级，否则皮带
		// 带料启动会造成堵料。
		if i > 0 {
			if err := d.gatePreviousReady(plan.Order[i-1], id); err != nil {
				d.abortDispatch(started, id, err)
				return err
			}
		}
		d.mu.Lock()
		d.state = model.SeqStageRun
		d.mu.Unlock()
		if err := d.belts.Start(id); err != nil {
			d.abortDispatch(started, id, err)
			return err
		}
		started = append(started, id)
		if err := d.waitRunning(id); err != nil {
			d.abortDispatch(started, id, err)
			return err
		}
	}
	d.mu.Lock()
	d.state = model.SeqAllRun
	d.mu.Unlock()
	d.bus.Publish(event.Event{Kind: event.KindSeqDispatch, Action: "all_run", Detail: plan.LineJoined()})
	return nil
}

func (d *Dispatcher) validateOrder(plan *Plan) error {
	if len(plan.Line) == 0 || len(plan.Order) == 0 {
		return fmt.Errorf("plan is empty")
	}
	if len(plan.Line) != len(plan.Order) {
		return fmt.Errorf("plan order has %d belts but line has %d", len(plan.Order), len(plan.Line))
	}
	seen := make(map[string]bool, len(plan.Order))
	for _, id := range plan.Order {
		if seen[id] {
			return fmt.Errorf("duplicate belt %s in start order", id)
		}
		seen[id] = true
		if Position(plan.Line, id) < 0 {
			return fmt.Errorf("belt %s is not part of the line %s", id, plan.LineJoined())
		}
		if err := d.belts.CanStart(id); err != nil {
			return err
		}
	}
	if !IsValidReverseOrder(plan.Line, plan.Order) {
		return fmt.Errorf("start order %v is not a valid reverse flow of line %v", plan.Order, plan.Line)
	}
	return nil
}

func (d *Dispatcher) waitRunning(id string) error {
	started := time.Now()
	deadline := started.Add(d.confirmTimeout)
	for {
		st, err := d.belts.Status(id)
		if err != nil {
			return fmt.Errorf("wait running %s: %w", id, err)
		}
		if st.State == model.BeltRunning {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("belt %s did not reach running within %s (state=%s)", id, d.confirmTimeout, st.State)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// gatePreviousReady enforces the reverse-flow startup invariant: the previous
// level (上一级, the downstream neighbour released earlier in the order) must
// be running (就绪) before the current level (本级) is released. It waits up to
// confirmTimeout for the previous level to reach running; if it never does,
// the current level is not released and dispatch aborts, preventing a belt
// from starting under load and jamming (堵料).
func (d *Dispatcher) gatePreviousReady(prev, cur string) error {
	started := time.Now()
	deadline := started.Add(d.confirmTimeout)
	for {
		st, err := d.belts.Status(prev)
		if err != nil {
			return fmt.Errorf("gate %s: previous %s: %w", cur, prev, err)
		}
		if st.State == model.BeltRunning {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("gate %s: previous %s not ready within %s (state=%s)", cur, prev, d.confirmTimeout, st.State)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func (d *Dispatcher) rollback(ids []string) {
	if len(ids) == 0 {
		return
	}
	for i := len(ids) - 1; i >= 0; i-- {
		_ = d.belts.Stop(ids[i])
	}
	d.bus.Publish(event.Event{Kind: event.KindSeqDispatch, Action: "rolled_back", Detail: strings.Join(ids, ",")})
}

func (d *Dispatcher) abortDispatch(started []string, id string, cause error) {
	d.rollback(started)
	d.resetState()
	d.bus.Publish(event.Event{Kind: event.KindSeqDispatch, Action: "aborted", Detail: id + ": " + cause.Error()})
}

func (d *Dispatcher) resetState() {
	d.mu.Lock()
	d.state = model.SeqIdle
	d.stoppedLine = false
	d.mu.Unlock()
}

func (d *Dispatcher) EmergencyStop(ids []string) error {
	var errs []error
	var stopped []string
	for _, id := range ids {
		if err := d.belts.EmergencyStop(id); err != nil {
			errs = append(errs, fmt.Errorf("emergency stop %s: %w", id, err))
			continue
		}
		stopped = append(stopped, id)
	}
	d.mu.Lock()
	if len(errs) == 0 {
		d.stoppedLine = true
		d.state = model.SeqFlush
	}
	d.mu.Unlock()
	if len(errs) > 0 {
		if len(stopped) > 0 {
			d.bus.Publish(event.Event{Kind: event.KindSeqDispatch, Action: "estop_partial", Detail: strings.Join(stopped, ",")})
		}
		return fmt.Errorf("emergency stop incomplete: %d stopped, %d failed: %w", len(stopped), len(errs), errors.Join(errs...))
	}
	return nil
}

func (d *Dispatcher) AutoStop(ids []string) error {
	var skipped []string
	for _, id := range ids {
		st, err := d.belts.Status(id)
		if err != nil {
			return err
		}
		if st.Local {
			skipped = append(skipped, id)
			continue
		}
		if err := d.belts.Stop(id); err != nil {
			return err
		}
	}
	if len(skipped) > 0 {
		d.bus.Publish(event.Event{Kind: event.KindLocalChange, Action: "auto_skipped", Detail: strings.Join(skipped, ",")})
	}
	return nil
}

func (d *Dispatcher) Rebuild() error {
	live := d.belts.Snapshot()
	if err := d.belts.Restore(live); err != nil {
		return err
	}
	d.mu.Lock()
	d.views = make(map[string]model.BeltStatus, len(live))
	for id, st := range live {
		d.views[id] = st.Clone()
	}
	stopped := false
	for _, st := range live {
		if st.Tripped || st.State == model.BeltStopped {
			stopped = true
			break
		}
	}
	d.stoppedLine = stopped
	d.state = model.SeqIdle
	d.mu.Unlock()
	d.bus.Publish(event.Event{Kind: event.KindSeqDispatch, Action: "rebuilt", Detail: fmt.Sprintf("%d belts", len(live))})
	return nil
}

func (d *Dispatcher) RecordSensor(rep model.SensorReport) error {
	return d.sensors.Record(rep)
}

func (d *Dispatcher) SensorLookup(sensorID string) (model.SensorReport, bool) {
	return d.sensors.Lookup(sensorID)
}

func (d *Dispatcher) SensorCount() int {
	return d.sensors.Count()
}

func (d *Dispatcher) State() model.SeqState {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.state
}

func (d *Dispatcher) Stopped() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.stoppedLine
}

func (d *Dispatcher) LastOrder() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]string(nil), d.line...)
}

type SensorTable struct {
	mu       sync.Mutex
	bySensor map[string]model.SensorReport
}

func NewSensorTable() *SensorTable {
	return &SensorTable{bySensor: make(map[string]model.SensorReport)}
}

func (t *SensorTable) Record(rep model.SensorReport) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.bySensor[rep.SensorID] = rep
	return nil
}

func (t *SensorTable) Lookup(sensorID string) (model.SensorReport, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	rep, ok := t.bySensor[sensorID]
	return rep, ok
}

func (t *SensorTable) Count() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.bySensor)
}
