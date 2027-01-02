package controller

import (
	"context"
	"errors"

	"my-tools/tools/translate/adapter"
)

type installTask struct {
	cancel context.CancelFunc
}

func (c *Controller) StartInstall() error {
	c.mu.Lock()
	if c.closed || c.busyLocked() {
		c.mu.Unlock()
		return ErrBusy
	}
	if len(c.state.Plan.Missing) == 0 {
		c.mu.Unlock()
		return nil
	}
	if c.adapter == nil {
		c.mu.Unlock()
		return ErrNoEngine
	}
	ids := make([]string, len(c.state.Plan.Missing))
	for i, asset := range c.state.Plan.Missing {
		ids[i] = asset.ID
	}
	c.beginInstallLocked()
	for _, id := range ids {
		c.launchInstallLocked(id, c.adapter)
	}
	c.notifyLocked()
	c.mu.Unlock()
	return nil
}

func (c *Controller) StartInstallAsset(id string) error {
	c.mu.Lock()
	if c.closed || c.activeOwner != taskNone || c.pendingFloat != nil {
		c.mu.Unlock()
		return ErrBusy
	}
	if c.adapter == nil {
		c.mu.Unlock()
		return ErrNoEngine
	}
	if _, active := c.installTasks[id]; active {
		c.mu.Unlock()
		return ErrBusy
	}
	if len(c.installTasks) == 0 {
		c.beginInstallLocked()
	}
	c.launchInstallLocked(id, c.adapter)
	c.notifyLocked()
	c.mu.Unlock()
	return nil
}

func (c *Controller) beginInstallLocked() {
	c.state.Installing = true
	c.state.Progress = adapter.Progress{Total: c.state.Plan.Bytes}
	c.state.IssueKind = ""
	c.state.Issue = ""
	if c.installTasks == nil {
		c.installTasks = map[string]*installTask{}
	}
	c.installProgress = map[string]adapter.Progress{}
}

func (c *Controller) launchInstallLocked(id string, ad adapter.Adapter) {
	ctx, cancel := context.WithCancel(c.ctx)
	task := &installTask{cancel: cancel}
	c.installTasks[id] = task
	go func() {
		err := ad.InstallAsset(ctx, id, func(p adapter.Progress) {
			c.post(func() {
				c.mu.Lock()
				defer c.mu.Unlock()
				if c.closed || c.installTasks[id] != task {
					return
				}
				c.installProgress[id] = p
				c.syncInstallProgressLocked()
				c.notifyLocked()
			})
		})
		c.post(func() {
			c.mu.Lock()
			if c.closed || c.installTasks[id] != task {
				c.mu.Unlock()
				return
			}
			delete(c.installTasks, id)
			cancel()
			c.refreshLocked()
			c.state.Installing = len(c.installTasks) > 0
			if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
				c.state.IssueKind = "install"
				c.state.Issue = err.Error()
			}
			c.syncInstallProgressLocked()
			if !c.state.Installing {
				c.installProgress = nil
				if c.pendingFloat != nil {
					if len(c.state.Plan.Missing) == 0 {
						c.startPendingFloatLocked()
					} else if c.pendingFloat.seq == c.floatingSeq {
						c.floating.Phase = FloatingMissing
						c.pendingFloat = nil
					}
				}
			}
			c.notifyLocked()
			c.mu.Unlock()
		})
	}()
}

func (c *Controller) syncInstallProgressLocked() {
	var sum adapter.Progress
	for _, p := range c.installProgress {
		sum.Downloaded += p.Downloaded
		sum.Total += p.Total
	}
	if sum.Total < c.state.Plan.Bytes {
		sum.Total = c.state.Plan.Bytes
	}
	c.state.Progress = sum
}

func (c *Controller) CancelInstall() {
	c.mu.Lock()
	tasks := make([]*installTask, 0, len(c.installTasks))
	for _, task := range c.installTasks {
		tasks = append(tasks, task)
	}
	c.mu.Unlock()
	for _, task := range tasks {
		task.cancel()
	}
}

func (c *Controller) CancelInstallAsset(id string) {
	c.mu.Lock()
	task := c.installTasks[id]
	c.mu.Unlock()
	if task != nil {
		task.cancel()
	}
}
