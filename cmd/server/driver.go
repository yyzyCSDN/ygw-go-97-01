package main

import (
	"time"
)

type SimDriver struct {
	startDelay time.Duration
}

func NewSimDriver(startDelay time.Duration) *SimDriver {
	return &SimDriver{startDelay: startDelay}
}

func (d *SimDriver) Start(id string) error {
	if d.startDelay > 0 {
		time.Sleep(d.startDelay)
	}
	return nil
}

func (d *SimDriver) Stop(id string) error {
	return nil
}

func (d *SimDriver) Healthy(id string) bool {
	return true
}
