package controller

import "sync"

func (c *Controller) settingsChanged() {
	settingsCtrl := c.settings
	if settingsCtrl == nil {
		return
	}
	raw := settingsCtrl.ToolSettings(ToolID)
	parsed := Defaults()
	if len(raw) > 0 {
		next, err := ParseSettings(raw)
		if err != nil {
			return
		}
		parsed = next
	}
	if parsed.Engine == "" {
		parsed.Engine = c.Settings().Engine
	}
	c.mu.Lock()
	if c.closed || c.applied == parsed {
		c.mu.Unlock()
		return
	}
	c.applied = parsed
	c.mu.Unlock()
	c.notifyConfig()
	c.notify()
}

var assetChangeHub struct {
	mu       sync.Mutex
	next     int
	watchers map[int]func()
}

func subscribeAssetChange(fn func()) func() {
	assetChangeHub.mu.Lock()
	if assetChangeHub.watchers == nil {
		assetChangeHub.watchers = map[int]func(){}
	}
	assetChangeHub.next++
	id := assetChangeHub.next
	assetChangeHub.watchers[id] = fn
	assetChangeHub.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			assetChangeHub.mu.Lock()
			delete(assetChangeHub.watchers, id)
			assetChangeHub.mu.Unlock()
		})
	}
}

func notifyAssetChange() {
	assetChangeHub.mu.Lock()
	fns := make([]func(), 0, len(assetChangeHub.watchers))
	for _, fn := range assetChangeHub.watchers {
		fns = append(fns, fn)
	}
	assetChangeHub.mu.Unlock()
	for _, fn := range fns {
		fn()
	}
}
