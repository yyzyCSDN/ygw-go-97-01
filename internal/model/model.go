package model

import (
	"errors"
	"fmt"
)

type BeltState int

const (
	BeltIdle BeltState = iota
	BeltStarting
	BeltRunning
	BeltStopping
	BeltStopped
)

func (s BeltState) String() string {
	switch s {
	case BeltStarting:
		return "starting"
	case BeltRunning:
		return "running"
	case BeltStopping:
		return "stopping"
	case BeltStopped:
		return "stopped"
	default:
		return "idle"
	}
}

type SensorKind int

const (
	SensorNormal SensorKind = iota
	SensorMisaligned
	SensorTearing
)

func (k SensorKind) String() string {
	switch k {
	case SensorMisaligned:
		return "misaligned"
	case SensorTearing:
		return "tearing"
	default:
		return "normal"
	}
}

func ParseSensorKind(s string) SensorKind {
	switch s {
	case "misaligned":
		return SensorMisaligned
	case "tearing":
		return SensorTearing
	default:
		return SensorNormal
	}
}

type SensorReport struct {
	BeltID   string
	SensorID string
	Kind     SensorKind
	At       int64
}

type BeltStatus struct {
	ID      string
	State   BeltState
	Local   bool
	Tripped bool
	Speed   int
	Seq     int64
}

func (b BeltStatus) Clone() BeltStatus {
	return b
}

type TripState int

const (
	TripArmed TripState = iota
	TripTripped
	TripResetting
	TripReset
)

func (s TripState) String() string {
	switch s {
	case TripTripped:
		return "tripped"
	case TripResetting:
		return "resetting"
	case TripReset:
		return "reset"
	default:
		return "armed"
	}
}

type SeqState int

const (
	SeqIdle SeqState = iota
	SeqStageWait
	SeqStageRun
	SeqAllRun
	SeqFlush
)

func (s SeqState) String() string {
	switch s {
	case SeqStageWait:
		return "stage_wait"
	case SeqStageRun:
		return "stage_run"
	case SeqAllRun:
		return "all_run"
	case SeqFlush:
		return "flush"
	default:
		return "idle"
	}
}

type StackerState int

const (
	StackerIdle StackerState = iota
	StackerMoving
	StackerStacking
)

func (s StackerState) String() string {
	switch s {
	case StackerMoving:
		return "moving"
	case StackerStacking:
		return "stacking"
	default:
		return "idle"
	}
}

type AlarmSeverity int

const (
	SeverityInfo AlarmSeverity = iota
	SeverityWarning
	SeverityCritical
)

func (s AlarmSeverity) String() string {
	switch s {
	case SeverityWarning:
		return "warning"
	case SeverityCritical:
		return "critical"
	default:
		return "info"
	}
}

type AlarmRecord struct {
	ID       string
	BeltID   string
	Kind     string
	Severity AlarmSeverity
	Message  string
	At       int64
}

type RunRecord struct {
	Seq    int64
	BeltID string
	Action string
	Detail string
	At     int64
}

type ConsoleSummary struct {
	Belts             []BeltStatus
	Healthy           map[string]bool
	LineState         string
	LineStopped       bool
	LastOrder         []string
	TripState         string
	TripStates        map[string]string
	Stackers          map[string]StackerState
	SensorCount       int
	AlarmCount        int
	CriticalAlarms    int
	RecordCount       int
	RecordSeq         int64
	OpenRecordHandles int
	EventCounts       map[string]int
	PendingEvents     int
	RecentEvents      []string
}

var (
	ErrBeltNotFound = errors.New("belt not found")
	ErrBeltTripped  = errors.New("belt is tripped")
	ErrBeltBusy     = errors.New("belt is busy")
)

func BeltNotFound(id string) error {
	return fmt.Errorf("%w: %s", ErrBeltNotFound, id)
}

func BeltTripped(id string) error {
	return fmt.Errorf("%w: %s", ErrBeltTripped, id)
}

func BeltBusy(id string, state BeltState) error {
	return fmt.Errorf("%w: %s is %s", ErrBeltBusy, id, state)
}
