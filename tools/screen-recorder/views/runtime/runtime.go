package runtime

import (
	"context"
	"sync"
	"time"

	"my-tools/tools/screen-recorder/controller"
	"my-tools/tools/screen-recorder/encoding"
	"my-tools/tools/screen-recorder/views/regionframe"
)

type Deps struct {
	Capture        Capture
	NewEncoder     encoding.Factory
	OutputDir      func() (string, error)
	Now            func() time.Time
	NewRegionFrame func(*controller.Controller) func()
}

type Runtime struct {
	ctrl    *controller.Controller
	deps    Deps
	quit    chan struct{}
	done    chan struct{}
	detach  func()
	stopOne sync.Once
	stopped sync.Mutex
	rfStop  func()
}

// Activate creates the recorder runtime with the real screen capture, encoder and folders.
func Activate(ctrl *controller.Controller) func() {
	return ActivateWith(ctrl, Deps{})
}

func ActivateWith(ctrl *controller.Controller, deps Deps) func() {
	if deps.Capture == nil {
		deps.Capture = desktopCapture{}
	}
	if deps.NewEncoder == nil {
		deps.NewEncoder = encoding.New
	}
	if deps.OutputDir == nil {
		deps.OutputDir = defaultOutputDir
	}
	if deps.Now == nil {
		deps.Now = time.Now
	}
	if deps.NewRegionFrame == nil {
		deps.NewRegionFrame = func(c *controller.Controller) func() {
			m := regionframe.New(c)
			return m.Stop
		}
	}
	cmds, detach := ctrl.AttachRuntime()
	r := &Runtime{
		ctrl:   ctrl,
		deps:   deps,
		quit:   make(chan struct{}),
		done:   make(chan struct{}),
		detach: detach,
		rfStop: deps.NewRegionFrame(ctrl),
	}
	go r.run(cmds)
	if dir, err := deps.OutputDir(); err == nil && dir != "" {
		ctrl.SetOutputDir(dir)
	}
	ctrl.RefreshSources()
	return func() {
		r.Stop()
		r.rfStop()
	}
}

func (r *Runtime) Stop() {
	r.stopOne.Do(func() {
		close(r.quit)
		<-r.done
		if r.detach != nil {
			r.detach()
		}
	})
}

func (r *Runtime) run(cmds <-chan controller.Command) {
	defer close(r.done)
	var active *session
	var activeDone <-chan struct{}
	for {
		select {
		case cmd, ok := <-cmds:
			if !ok {
				if active != nil {
					active.stop()
					<-activeDone
				}
				return
			}
			switch cmd.Kind {
			case controller.CommandRefresh:
				go r.refresh()
			case controller.CommandStart:
				if active != nil {
					<-activeDone
					active, activeDone = nil, nil
				}
				active = newSession(r.ctrl, cmd.Request, r.deps.Capture, r.deps.NewEncoder, r.deps.OutputDir, r.deps.Now)
				activeDone = active.done
				go active.run()
			case controller.CommandStop:
				if active != nil {
					active.stop()
					<-activeDone
					active, activeDone = nil, nil
				}
			}
		case <-activeDone:
			active, activeDone = nil, nil
		case <-r.quit:
			if active != nil {
				active.stop()
				<-activeDone
			}
			return
		}
	}
}

func (r *Runtime) refresh() {
	displays, windows := r.deps.Capture.List(context.Background())
	r.ctrl.SetSources(displays, windows)
}
