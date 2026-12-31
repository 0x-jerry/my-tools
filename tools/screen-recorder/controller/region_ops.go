package controller

import "my-tools/tools/screen-recorder/region"

func (c *Controller) OpenRegion(displayID int64) error {
	c.mu.Lock()
	if c.closed || !c.attached {
		c.mu.Unlock()
		return ErrNotReady
	}
	if c.state.Phase.Active() {
		c.mu.Unlock()
		return ErrRegionLocked
	}
	d, ok := c.displayLocked(displayID)
	if !ok {
		c.mu.Unlock()
		return ErrNoDisplay
	}
	if c.state.Region.Open && c.state.Region.Selection.Display.ID == d.ID {
		c.mu.Unlock()
		c.notify()
		return nil
	}
	r := region.Default(d)
	c.state.Region = RegionState{
		Open:      true,
		Selection: region.Selection{Display: d, Rect: r},
		Layout:    region.LayoutFor(d, r),
	}
	c.mu.Unlock()
	c.notify()
	return nil
}

func (c *Controller) CloseRegion() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	if c.state.Phase.Active() {
		c.mu.Unlock()
		return ErrRegionLocked
	}
	if !c.state.Region.Open {
		c.mu.Unlock()
		return nil
	}
	c.state.Region = RegionState{}
	c.mu.Unlock()
	c.notify()
	return nil
}

func (c *Controller) ResetRegion() error {
	c.mu.Lock()
	if c.state.Phase.Active() {
		c.mu.Unlock()
		return ErrRegionLocked
	}
	if !c.state.Region.Open {
		c.mu.Unlock()
		return ErrRegionClosed
	}
	d := c.state.Region.Selection.Display
	r := region.Default(d)
	c.state.Region.Selection.Rect = r
	c.state.Region.Layout = region.LayoutFor(d, r)
	c.mu.Unlock()
	c.notify()
	return nil
}

func (c *Controller) MoveRegion(dx, dy int) error {
	c.mu.Lock()
	if c.state.Phase.Active() {
		c.mu.Unlock()
		return ErrRegionLocked
	}
	if !c.state.Region.Open {
		c.mu.Unlock()
		return ErrRegionClosed
	}
	d := c.state.Region.Selection.Display
	r := region.Move(d, c.state.Region.Selection.Rect, dx, dy)
	c.state.Region.Selection.Rect = r
	c.state.Region.Layout = region.LayoutFor(d, r)
	c.mu.Unlock()
	c.notify()
	return nil
}

func (c *Controller) ResizeRegionAt(h region.Handle, x, y int) error {
	c.mu.Lock()
	if c.state.Phase.Active() {
		c.mu.Unlock()
		return ErrRegionLocked
	}
	if !c.state.Region.Open {
		c.mu.Unlock()
		return ErrRegionClosed
	}
	d := c.state.Region.Selection.Display
	r := region.ResizeAt(d, c.state.Region.Selection.Rect, h, x-d.Bounds.X, y-d.Bounds.Y)
	c.state.Region.Selection.Rect = r
	c.state.Region.Layout = region.LayoutFor(d, r)
	c.mu.Unlock()
	c.notify()
	return nil
}

func (c *Controller) ResizeRegion(h region.Handle, dx, dy int) error {
	c.mu.Lock()
	if c.state.Phase.Active() {
		c.mu.Unlock()
		return ErrRegionLocked
	}
	if !c.state.Region.Open {
		c.mu.Unlock()
		return ErrRegionClosed
	}
	d := c.state.Region.Selection.Display
	r := region.Resize(d, c.state.Region.Selection.Rect, h, dx, dy)
	c.state.Region.Selection.Rect = r
	c.state.Region.Layout = region.LayoutFor(d, r)
	c.mu.Unlock()
	c.notify()
	return nil
}
