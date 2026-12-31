package update

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	updatecontroller "my-tools/internal/controller/update"
)

type fakeRelease struct {
	version string
	install func(context.Context, func(int64, int64)) error
}

func (r *fakeRelease) Version() string { return r.version }
func (r *fakeRelease) Install(ctx context.Context, progress func(int64, int64)) error {
	return r.install(ctx, progress)
}

type fakeBackend struct {
	check    func(context.Context) (updatecontroller.Release, error)
	relaunch int
}

func (f *fakeBackend) Check(ctx context.Context) (updatecontroller.Release, error) {
	return f.check(ctx)
}
func (f *fakeBackend) Relaunch() { f.relaunch++ }

type dispatcher struct {
	mu  sync.Mutex
	fns []func()
}

func (d *dispatcher) post(fn func()) {
	d.mu.Lock()
	d.fns = append(d.fns, fn)
	d.mu.Unlock()
}
func (d *dispatcher) drain() {
	for {
		d.mu.Lock()
		if len(d.fns) == 0 {
			d.mu.Unlock()
			return
		}
		fn := d.fns[0]
		d.fns = d.fns[1:]
		d.mu.Unlock()
		fn()
	}
}

func tester(t *testing.T, ctrl *updatecontroller.Controller, compact bool) *ui.Tester {
	t.Helper()
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			Control(ctrl, "9.9.9", compact)
			Status(ctrl)
		})
	}
	tt := ui.NewTester(view, 600, 200)
	t.Cleanup(tt.Close)
	return tt
}

func pump(tt *ui.Tester, d *dispatcher, what string, cond func() bool) {
	for range 2000 {
		if d != nil {
			d.drain()
		}
		tt.Frame()
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t := what + " timed out"
	panic(t + ": " + tt.Texts()[0])
}

func TestControlFlowAndFormatting(t *testing.T) {
	d := &dispatcher{}
	gate := make(chan struct{})
	rel := &fakeRelease{version: "2.1.0", install: func(_ context.Context, progress func(int64, int64)) error {
		progress(1<<20, 0)
		progress(2<<20, 4<<20)
		<-gate
		return nil
	}}
	be := &fakeBackend{check: func(context.Context) (updatecontroller.Release, error) { return rel, nil }}
	ctrl := updatecontroller.New(be, d.post, time.Hour)
	tt := tester(t, ctrl, false)
	pump(tt, d, "idle", func() bool { return tt.HasText("检查更新") })
	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	pump(tt, d, "download", func() bool { return tt.HasText("下载 v2.1.0") })
	if err := tt.Click("下载 v2.1.0"); err != nil {
		t.Fatal(err)
	}
	pump(tt, d, "progress", func() bool { return tt.HasText("2.0MB/4.0MB") })
	close(gate)
	pump(tt, d, "restart", func() bool { return tt.HasText("重启") })
	if err := tt.Click("重启"); err != nil {
		t.Fatal(err)
	}
	if be.relaunch != 1 {
		t.Fatalf("relaunch = %d", be.relaunch)
	}
}

func TestControlUnknownTotalAndStatus(t *testing.T) {
	d := &dispatcher{}
	gate := make(chan struct{})
	rel := &fakeRelease{version: "3.0.0", install: func(_ context.Context, progress func(int64, int64)) error {
		progress(1<<20, 0)
		<-gate
		return nil
	}}
	be := &fakeBackend{check: func(context.Context) (updatecontroller.Release, error) { return rel, nil }}
	ctrl := updatecontroller.New(be, d.post, time.Hour)
	tt := tester(t, ctrl, true)
	pump(tt, d, "idle", func() bool { return tt.HasText("检查更新") })
	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	pump(tt, d, "download", func() bool { return tt.HasText("下载 v3.0.0") })
	if err := tt.Click("下载 v3.0.0"); err != nil {
		t.Fatal(err)
	}
	pump(tt, d, "progress unknown", func() bool { return tt.HasText("1.0MB") })
	close(gate)
	pump(tt, d, "restart", func() bool { return tt.HasText("重启") })

	be.check = func(context.Context) (updatecontroller.Release, error) {
		return nil, updatecontroller.ErrUnavailable
	}
	ctrl2 := updatecontroller.New(be, d.post, time.Hour)
	tt2 := tester(t, ctrl2, false)
	pump(tt2, d, "idle", func() bool { return tt2.HasText("检查更新") })
	if err := tt2.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	pump(tt2, d, "unavailable", func() bool { return tt2.HasText("错误详情") })
	if tt2.HasText("当前版本不支持自动更新") {
		t.Fatal("inline unavailable text still visible")
	}
	if tt2.HasText("检查更新") {
		t.Fatal("check button shown when updates unavailable")
	}

	tt3 := tester(t, nil, true)
	if !tt3.HasText("检查更新") {
		t.Fatalf("nil controller missing button: %v", tt3.Texts())
	}
	if err := tt3.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
}
