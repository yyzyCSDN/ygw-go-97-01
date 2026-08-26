package main

import (
	"fmt"
	"path/filepath"
	"time"

	"coalconveyor/internal/alarm"
	"coalconveyor/internal/belt"
	"coalconveyor/internal/config"
	"coalconveyor/internal/console"
	"coalconveyor/internal/event"
	"coalconveyor/internal/model"
	"coalconveyor/internal/record"
	"coalconveyor/internal/seq"
	"coalconveyor/internal/stacker"
	"coalconveyor/internal/trip"
)

type App struct {
	cfg      config.Config
	webDir   string
	bus      *event.Bus
	belts    *belt.Service
	store    *belt.MemStore
	planner  *seq.Planner
	dispatch *seq.Dispatcher
	trip     *trip.EmStop
	stacker  *stacker.Linkage
	alarms   *alarm.Manager
	records  *record.Recorder
	console  *console.Console
	server   *Server
	stopTick chan struct{}
}

func NewApp(cfg config.Config, webDir string) (*App, error) {
	ids := []string{"b1", "b2", "b3"}
	store := belt.NewMemStore(ids)
	bus := event.NewBus(cfg.EventCapacity)
	bus.Start()
	driver := NewSimDriver(30 * time.Millisecond)
	beltSvc := belt.NewService(store, bus, driver, cfg.StartTimeout)
	planner := seq.NewPlanner(beltSvc)
	dispatch := seq.NewDispatcher(beltSvc, bus, cfg.ConfirmTimeout)
	tripSvc := trip.NewEmStop(bus)
	tripSvc.Watch()
	recDir := filepath.Join(cfg.DataDir, "records")
	rec, err := record.NewRecorder(recDir, cfg.RecordLimit, bus)
	if err != nil {
		bus.Stop()
		return nil, err
	}
	stackerSvc := stacker.NewLinkage(bus, dispatch, rec)
	alarmMgr := alarm.NewManager(bus, dispatch, rec)
	alarmMgr.SetLine(ids)
	alarmMgr.Watch()
	cons := console.NewConsole(beltSvc, planner, dispatch, tripSvc, stackerSvc, alarmMgr, rec, bus)
	bus.Subscribe(event.KindBeltState, func(ev event.Event) {
		_ = rec.Append(model.RunRecord{
			BeltID: ev.BeltID,
			Action: ev.Action,
			Detail: fmt.Sprintf("seq=%d", ev.Seq),
		})
	})
	srv := NewServer(cfg.Addr, webDir, cons, bus)
	return &App{
		cfg:      cfg,
		webDir:   webDir,
		bus:      bus,
		belts:    beltSvc,
		store:    store,
		planner:  planner,
		dispatch: dispatch,
		trip:     tripSvc,
		stacker:  stackerSvc,
		alarms:   alarmMgr,
		records:  rec,
		console:  cons,
		server:   srv,
	}, nil
}

func (a *App) Start() error {
	if err := a.server.Start(); err != nil {
		return err
	}
	a.startWatchdog()
	return nil
}

func (a *App) Stop() error {
	if a.stopTick != nil {
		close(a.stopTick)
		a.stopTick = nil
	}
	if err := a.server.Stop(); err != nil {
		return err
	}
	if err := a.records.Close(); err != nil {
		return err
	}
	a.bus.Stop()
	return nil
}

func (a *App) startWatchdog() {
	stop := make(chan struct{})
	a.stopTick = stop
	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				for id, healthy := range a.belts.Health() {
					if healthy {
						continue
					}
					_ = a.records.Append(model.RunRecord{
						BeltID: id,
						Action: "health",
						Detail: "driver unhealthy",
					})
					a.bus.Publish(event.Event{
						Kind:   event.KindAlarmRaised,
						BeltID: id,
						Action: "health",
						Detail: "driver unhealthy",
					})
				}
			case <-stop:
				return
			}
		}
	}()
}
