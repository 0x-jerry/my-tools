package tray

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	updatecontroller "my-tools/internal/controller/update"
)

func TestTrayWindowActions(t *testing.T) {
	oldVersion := mygo.App.Version()
	mygo.App.SetVersion("9.9.9")
	t.Cleanup(func() { mygo.App.SetVersion(oldVersion) })
	var opened, quit atomic.Int32
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			View(Actions{
				OnOpenApp: func() { opened.Add(1) },
				OnQuit:    func() { quit.Add(1) },
				Sections: []Section{{
					ID: "fake",
					View: func() {
						components.Text("假工具面板", components.TextBody)
					},
				}},
			})()
		})
	}
	tt := ui.NewTester(view, 320, 220)
	if !tt.HasText("My Tools") || !tt.HasText("假工具面板") || !tt.HasText("版本 9.9.9") {
		t.Fatalf("tray text missing: %v", tt.Texts())
	}
	if err := tt.Click("打开应用"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("退出"); err != nil {
		t.Fatal(err)
	}
	if opened.Load() != 1 || quit.Load() != 1 {
		t.Fatalf("opened=%d quit=%d", opened.Load(), quit.Load())
	}
}

type trayRelease struct {
	version string
	install func(context.Context, func(int64, int64)) error
}

func (r *trayRelease) Version() string { return r.version }
func (r *trayRelease) Install(ctx context.Context, progress func(int64, int64)) error {
	return r.install(ctx, progress)
}

type trayBackend struct {
	check    func(context.Context) (updatecontroller.Release, error)
	relaunch atomic.Int32
}

func (b *trayBackend) Check(ctx context.Context) (updatecontroller.Release, error) {
	return b.check(ctx)
}
func (b *trayBackend) Relaunch() { b.relaunch.Add(1) }

type trayQueue struct {
	mu  sync.Mutex
	fns []func()
}

func (q *trayQueue) post(fn func()) {
	q.mu.Lock()
	q.fns = append(q.fns, fn)
	q.mu.Unlock()
}
func (q *trayQueue) drain() {
	for {
		q.mu.Lock()
		if len(q.fns) == 0 {
			q.mu.Unlock()
			return
		}
		fn := q.fns[0]
		q.fns = q.fns[1:]
		q.mu.Unlock()
		fn()
	}
}

func TestTrayUpdateErrorDetailsAction(t *testing.T) {
	q := &trayQueue{}
	be := &trayBackend{check: func(context.Context) (updatecontroller.Release, error) {
		return nil, context.DeadlineExceeded
	}}
	ctrl := updatecontroller.New(be, q.post, time.Hour)
	clicked := 0
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			View(Actions{
				Update:            ctrl,
				OnViewUpdateError: func() { clicked++ },
				OnOpenApp:         func() {},
				OnQuit:            func() {},
			})()
		})
	}
	tt := ui.NewTester(view, 320, 242)
	defer tt.Close()
	pump := func(what string, cond func() bool) {
		for range 2000 {
			q.drain()
			tt.Frame()
			if cond() {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatalf("timed out waiting for %s: %v", what, tt.Texts())
	}
	pump("idle", func() bool { return tt.HasText("检查更新") })
	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	pump("check error", func() bool { return tt.HasText("错误详情") })
	if tt.HasText("检查更新失败：context deadline exceeded") {
		t.Fatalf("inline check error still visible: %v", tt.Texts())
	}
	if err := tt.Click("错误详情"); err != nil {
		t.Fatal(err)
	}
	if clicked != 1 {
		t.Fatalf("view error details clicks = %d", clicked)
	}
}

func TestTrayUpdateButtonFlow(t *testing.T) {
	oldVersion := mygo.App.Version()
	mygo.App.SetVersion("9.9.9")
	t.Cleanup(func() { mygo.App.SetVersion(oldVersion) })

	q := &trayQueue{}
	checkGate := make(chan struct{})
	installGate := make(chan struct{})
	rel := &trayRelease{version: "9.9.9", install: func(_ context.Context, progress func(int64, int64)) error {
		progress(1<<20, 2<<20)
		<-installGate
		return nil
	}}
	be := &trayBackend{check: func(context.Context) (updatecontroller.Release, error) {
		<-checkGate
		return rel, nil
	}}
	ctrl := updatecontroller.New(be, q.post, time.Hour)

	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			View(Actions{
				Update:    ctrl,
				OnOpenApp: func() {},
				OnQuit:    func() {},
			})()
		})
	}
	tt := ui.NewTester(view, 320, 242)
	defer tt.Close()
	pump := func(what string, cond func() bool) {
		for range 2000 {
			q.drain()
			tt.Frame()
			if cond() {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatalf("timed out waiting for %s: %v", what, tt.Texts())
	}
	pump("idle", func() bool { return tt.HasText("检查更新") })
	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	pump("checking", func() bool { return tt.HasText("检查中") })
	close(checkGate)
	pump("available", func() bool { return tt.HasText("下载 v9.9.9") })
	if err := tt.Click("下载 v9.9.9"); err != nil {
		t.Fatal(err)
	}
	pump("progress", func() bool { return tt.HasText("1.0MB/2.0MB") })
	close(installGate)
	pump("restart", func() bool { return tt.HasText("重启") })
	if err := tt.Click("重启"); err != nil {
		t.Fatal(err)
	}
	if be.relaunch.Load() != 1 {
		t.Fatalf("relaunch = %d", be.relaunch.Load())
	}
}
