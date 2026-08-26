package record_test

import (
	"testing"

	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
	"coalconveyor/internal/record"
)

func TestRecordHandleReleasedAfterWrite(t *testing.T) {
	bus := event.NewBus(16)
	bus.Start()
	defer bus.Stop()
	rec, err := record.NewRecorder(t.TempDir(), 100, bus)
	if err != nil {
		t.Fatal(err)
	}
	defer rec.Close()
	for i := 0; i < 20; i++ {
		if err := rec.Append(model.RunRecord{BeltID: "b1", Action: "running", Detail: "seq=1"}); err != nil {
			t.Fatal(err)
		}
	}
	if n := rec.OpenCount(); n > 1 {
		t.Fatalf("record file handles not released: open=%d want <=1", n)
	}
}
