package event

import (
	"sync"

	"coalconveyor/internal/model"
)

const (
	KindSensorReport = "sensor.report"
	KindBeltState    = "belt.state"
	KindTripTrigger  = "trip.trigger"
	KindTripReset    = "trip.reset"
	KindAlarmRaised  = "alarm.raised"
	KindSeqDispatch  = "seq.dispatch"
	KindLocalChange  = "belt.local"
	KindRecordWritten = "record.written"
)

type Event struct {
	Kind     string
	BeltID   string
	SensorID string
	Action   string
	Detail   string
	Seq      int64
	Status   model.BeltStatus
}

type Handler func(Event)

type Bus struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
	all      []Handler
	buffer   chan Event
	done     chan struct{}
	once     sync.Once
	wg       sync.WaitGroup
}

func NewBus(capacity int) *Bus {
	return &Bus{
		handlers: make(map[string][]Handler),
		buffer:   make(chan Event, capacity),
		done:     make(chan struct{}),
	}
}

func (b *Bus) Start() {
	b.wg.Add(1)
	go b.dispatchLoop()
}

func (b *Bus) Stop() {
	b.once.Do(func() {
		close(b.done)
	})
	b.wg.Wait()
}

func (b *Bus) Publish(ev Event) {
	select {
	case b.buffer <- ev:
	default:
		select {
		case b.buffer <- ev:
		case <-b.done:
		}
	}
}

func (b *Bus) Len() int {
	return len(b.buffer)
}

func (b *Bus) Subscribe(kind string, handler Handler) func() {
	b.mu.Lock()
	b.handlers[kind] = append(b.handlers[kind], handler)
	index := len(b.handlers[kind]) - 1
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		list := b.handlers[kind]
		if index < len(list) {
			b.handlers[kind] = append(list[:index], list[index+1:]...)
		}
		b.mu.Unlock()
	}
}

func (b *Bus) SubscribeAll(handler Handler) func() {
	b.mu.Lock()
	b.all = append(b.all, handler)
	index := len(b.all) - 1
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		if index < len(b.all) {
			b.all = append(b.all[:index], b.all[index+1:]...)
		}
		b.mu.Unlock()
	}
}

func (b *Bus) dispatchLoop() {
	defer b.wg.Done()
	for {
		select {
		case ev := <-b.buffer:
			b.dispatch(ev)
		case <-b.done:
			for {
				select {
				case ev := <-b.buffer:
					b.dispatch(ev)
				default:
					return
				}
			}
		}
	}
}

func (b *Bus) dispatch(ev Event) {
	b.mu.RLock()
	handlers := append([]Handler(nil), b.handlers[ev.Kind]...)
	handlers = append(handlers, b.all...)
	b.mu.RUnlock()
	for _, handler := range handlers {
		handler(ev)
	}
}
