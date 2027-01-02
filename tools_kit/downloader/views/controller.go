package views

import (
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/tools_kit/downloader"
)

type Config struct {
	Title       string
	Description string
	Visible     func(id string, st downloader.State) bool
	Disabled    func(id string, st downloader.State) bool
}

type Options struct {
	Manager   func() *downloader.Manager
	Subscribe func(func()) func()
	Config    func() Config
	Download  func(id string)
	Cancel    func(id string)
	Delete    func(id string)
}

type Controller struct {
	opts     Options
	rev      *ui.Signal[int]
	post     func(func())
	mu       sync.Mutex
	bound    bool
	unwatch  []func()
	open     map[string]*ui.Signal[bool]
	disposed atomic.Bool
}

func NewController(opts Options) *Controller {
	return &Controller{opts: opts, rev: ui.NewSignal(0), open: map[string]*ui.Signal[bool]{}}
}

func (c *Controller) bind() {
	if c == nil || c.disposed.Load() {
		return
	}
	c.mu.Lock()
	if c.bound {
		c.mu.Unlock()
		return
	}
	c.bound = true
	if c.post == nil {
		c.post = ui.Current().Post
	}
	post := c.post
	notify := func() {
		if c.disposed.Load() {
			return
		}
		post(func() {
			if c.disposed.Load() {
				return
			}
			c.rev.Set(c.rev.Peek() + 1)
		})
	}
	var unwatch []func()
	if mgr := c.manager(); mgr != nil {
		unwatch = append(unwatch, mgr.Subscribe(notify))
	}
	if c.opts.Subscribe != nil {
		unwatch = append(unwatch, c.opts.Subscribe(notify))
	}
	c.unwatch = unwatch
	c.mu.Unlock()
	ui.OnCleanup(c.close)
}

func (c *Controller) close() {
	if c == nil {
		return
	}
	c.disposed.Store(true)
	c.mu.Lock()
	unwatch := c.unwatch
	c.unwatch = nil
	c.mu.Unlock()
	for _, fn := range unwatch {
		if fn != nil {
			fn()
		}
	}
}

func (c *Controller) manager() *downloader.Manager {
	if c.opts.Manager == nil {
		return nil
	}
	return c.opts.Manager()
}

func (c *Controller) Download(id string) {
	if c.opts.Download != nil {
		c.opts.Download(id)
	}
}

func (c *Controller) Cancel(id string) {
	if c.opts.Cancel != nil {
		c.opts.Cancel(id)
	}
}

func (c *Controller) Delete(id string) {
	if c.opts.Delete != nil {
		c.opts.Delete(id)
	}
}

func (c *Controller) openSignal(id string) *ui.Signal[bool] {
	if c.open == nil {
		c.open = map[string]*ui.Signal[bool]{}
	}
	sig, ok := c.open[id]
	if !ok {
		sig = ui.NewSignal(false)
		c.open[id] = sig
	}
	return sig
}

func (c *Controller) config() Config {
	if c.opts.Config == nil {
		return Config{}
	}
	return c.opts.Config()
}

func (c *Controller) state(id string) downloader.State {
	c.rev.Get()
	mgr := c.manager()
	if mgr == nil {
		return downloader.State{ID: id}
	}
	return mgr.State(id)
}

func (c *Controller) visible(id string) bool {
	cfg := c.config()
	if cfg.Visible == nil {
		return true
	}
	return cfg.Visible(id, c.state(id))
}

func (c *Controller) disabled(id string) bool {
	cfg := c.config()
	if cfg.Disabled == nil {
		return false
	}
	return cfg.Disabled(id, c.state(id))
}
