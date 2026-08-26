package record

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
)

type Recorder struct {
	dir     string
	path    string
	limit   int
	bus     *event.Bus
	mu      sync.Mutex
	seq     int64
	current *os.File
	recent  []model.RunRecord
}

func NewRecorder(dir string, limit int, bus *event.Bus) (*Recorder, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Recorder{
		dir:   dir,
		path:  filepath.Join(dir, "run.log"),
		limit: limit,
		bus:   bus,
	}, nil
}

func (r *Recorder) Append(rec model.RunRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seq++
	rec.Seq = r.seq
	rec.At = time.Now().Unix()
	if err := r.ensureOpen(); err != nil {
		return err
	}
	if _, err := r.current.WriteString(r.render(rec)); err != nil {
		return err
	}
	r.recent = append(r.recent, rec)
	if len(r.recent) > r.limit {
		r.recent = r.recent[len(r.recent)-r.limit:]
	}
	r.bus.Publish(event.Event{
		Kind:   event.KindRecordWritten,
		BeltID: rec.BeltID,
		Action: rec.Action,
		Seq:    rec.Seq,
	})
	return nil
}

func (r *Recorder) ensureOpen() error {
	if r.current != nil {
		return nil
	}
	f, err := os.OpenFile(r.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	r.current = f
	return nil
}

func (r *Recorder) List(limit int) []model.RunRecord {
	r.mu.Lock()
	defer r.mu.Unlock()
	if limit <= 0 || limit > len(r.recent) {
		limit = len(r.recent)
	}
	out := make([]model.RunRecord, limit)
	copy(out, r.recent[len(r.recent)-limit:])
	return out
}

func (r *Recorder) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.recent)
}

func (r *Recorder) Seq() int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.seq
}

func (r *Recorder) OpenCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.current != nil {
		return 1
	}
	return 0
}

func (r *Recorder) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.current != nil {
		err := r.current.Close()
		r.current = nil
		return err
	}
	return nil
}

func (r *Recorder) render(rec model.RunRecord) string {
	return fmt.Sprintf("%016x|%s|%s|%s|%d\n", fingerprint(rec), rec.BeltID, rec.Action, rec.Detail, rec.At)
}
