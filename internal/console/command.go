package console

import "coalconveyor/internal/model"

func (c *Console) StartLine(ids []string) error {
	plan, err := c.planner.Build(ids)
	if err != nil {
		return err
	}
	return c.dispatch.Dispatch(plan)
}

func (c *Console) StopLine(ids []string) error {
	return c.dispatch.EmergencyStop(ids)
}

func (c *Console) AutoStopLine(ids []string) error {
	return c.dispatch.AutoStop(ids)
}

func (c *Console) SetLocal(id string, local bool) error {
	return c.belts.SetLocal(id, local)
}

func (c *Console) ReportSensor(id string, sensor string, kind model.SensorKind) error {
	return c.belts.ApplySensor(id, sensor, kind)
}

func (c *Console) ResetTrip(id string) error {
	if err := c.trip.Reset(id); err != nil {
		return err
	}
	return c.belts.Reset(id)
}

func (c *Console) Recover(ids []string) error {
	if err := c.trip.ResetAll(ids); err != nil {
		return err
	}
	for _, id := range ids {
		if err := c.belts.Reset(id); err != nil {
			return err
		}
	}
	if err := c.dispatch.Rebuild(); err != nil {
		return err
	}
	return c.alarms.Recover(ids)
}

func (c *Console) RotateRecords() error {
	return c.records.Rotate()
}
