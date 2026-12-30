package about

import (
	"context"
	"errors"
	"fmt"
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
	relaunch atomic.Int32
}

func (f *fakeBackend) Check(ctx context.Context) (updatecontroller.Release, error) {
	return f.check(ctx)
}
func (f *fakeBackend) Relaunch() { f.relaunch.Add(1) }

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

func newTester(t *testing.T, updates *updatecontroller.Controller, height float32) (*ui.Tester, *dispatcher) {
	t.Helper()
	oldVersion := mygo.App.Version()
	mygo.App.SetVersion("9.9.9")
	t.Cleanup(func() { mygo.App.SetVersion(oldVersion) })
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			About(updates)
		})
	}
	tt := ui.NewTester(view, 1200, height)
	t.Cleanup(tt.Close)
	return tt, nil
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
	panic(fmt.Sprintf("timed out waiting for %s; texts=%v", what, tt.Texts()))
}

func TestAboutPageActionsAndUpdateFlow(t *testing.T) {
	oldOpen := openLogFolder
	logOpened := 0
	openLogFolder = func() { logOpened++ }
	t.Cleanup(func() { openLogFolder = oldOpen })

	d := &dispatcher{}
	staged := make(chan struct{})
	gate := make(chan struct{})
	rel := &fakeRelease{
		version: "2.0.0",
		install: func(_ context.Context, progress func(int64, int64)) error {
			progress(1<<20, 4<<20)
			close(staged)
			<-gate
			return nil
		},
	}
	be := &fakeBackend{check: func(context.Context) (updatecontroller.Release, error) { return rel, nil }}
	ctrl := updatecontroller.New(be, d.post, time.Hour)
	tt, _ := newTester(t, ctrl, 1200)

	pump(tt, d, "about page", func() bool {
		return tt.HasText("版本 9.9.9") && tt.HasText("检查更新") && tt.HasText("日志")
	})
	if tt.HasText("软件更新") {
		t.Fatalf("standalone updates card still visible: %v", tt.Texts())
	}
	if tt.HasText("app.mytools.desktop") || tt.HasText("复制应用标识符") {
		t.Fatalf("identifier visible: %v", tt.Texts())
	}
	if tt.HasText("MIT License") || tt.HasText("MyGo — MIT 许可证") {
		t.Fatalf("expanded panels visible before click: %v", tt.Texts())
	}
	if err := tt.Click("查看许可证"); err != nil {
		t.Fatal(err)
	}
	pump(tt, d, "license details", func() bool { return tt.HasText("MIT License") })
	if err := tt.Click("查看组件"); err != nil {
		t.Fatal(err)
	}
	pump(tt, d, "notices", func() bool { return tt.HasText("MyGo — MIT 许可证") })

	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	pump(tt, d, "available", func() bool { return tt.HasText("下载 v2.0.0") })
	if err := tt.Click("下载 v2.0.0"); err != nil {
		t.Fatal(err)
	}
	pump(tt, d, "progress", func() bool { return tt.HasText("1.0MB/4.0MB") })
	<-staged
	close(gate)
	pump(tt, d, "restart", func() bool { return tt.HasText("重启") })
	if err := tt.Click("重启"); err != nil {
		t.Fatal(err)
	}
	if be.relaunch.Load() != 1 {
		t.Fatalf("relaunch = %d", be.relaunch.Load())
	}
	if err := tt.Click("打开日志文件夹"); err != nil {
		t.Fatal(err)
	}
	if logOpened != 1 {
		t.Fatalf("log folder opens = %d", logOpened)
	}
}

func TestAboutCheckingAndUpToDate(t *testing.T) {
	d := &dispatcher{}
	gate := make(chan struct{})
	be := &fakeBackend{check: func(context.Context) (updatecontroller.Release, error) {
		<-gate
		return nil, nil
	}}
	ctrl := updatecontroller.New(be, d.post, time.Hour)
	tt, _ := newTester(t, ctrl, 900)
	pump(tt, d, "about page", func() bool { return tt.HasText("检查更新") })
	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	pump(tt, d, "checking", func() bool { return tt.HasText("检查中") })
	close(gate)
	pump(tt, d, "up to date", func() bool { return tt.HasText("已是最新版本") && tt.HasText("检查更新") })
}

func TestAboutUpdateErrors(t *testing.T) {
	d := &dispatcher{}
	be := &fakeBackend{check: func(context.Context) (updatecontroller.Release, error) {
		return nil, updatecontroller.ErrUnavailable
	}}
	ctrl := updatecontroller.New(be, d.post, time.Hour)
	tt, _ := newTester(t, ctrl, 900)
	pump(tt, d, "about page", func() bool { return tt.HasText("检查更新") })
	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	pump(tt, d, "unavailable", func() bool { return tt.HasText("错误详情") })
	if tt.HasText("当前版本不支持自动更新") {
		t.Fatalf("inline unavailable text still visible: %v", tt.Texts())
	}
	if err := tt.Click("错误详情"); err != nil {
		t.Fatal(err)
	}
	pump(tt, d, "unavailable details", func() bool {
		return tt.HasText("更新错误详情") && tt.HasText("当前版本不支持自动更新")
	})
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	pump(tt, d, "dialog closed", func() bool { return !tt.HasText("更新错误详情") })

	rel := &fakeRelease{version: "3.0.0", install: func(context.Context, func(int64, int64)) error {
		return errors.New("disk full")
	}}
	be.check = func(context.Context) (updatecontroller.Release, error) { return rel, nil }
	ctrl2 := updatecontroller.New(be, d.post, time.Hour)
	tt2, _ := newTester(t, ctrl2, 900)
	pump(tt2, d, "about page", func() bool { return tt2.HasText("检查更新") })
	if err := tt2.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	pump(tt2, d, "available", func() bool { return tt2.HasText("下载 v3.0.0") })
	if err := tt2.Click("下载 v3.0.0"); err != nil {
		t.Fatal(err)
	}
	pump(tt2, d, "install error", func() bool {
		return tt2.HasText("错误详情") && tt2.HasText("下载 v3.0.0")
	})
	if tt2.HasText("安装更新失败：disk full") {
		t.Fatalf("inline install error still visible: %v", tt2.Texts())
	}
}

func TestAboutUpdateErrorDetailsDialog(t *testing.T) {
	d := &dispatcher{}
	rel := &fakeRelease{version: "3.0.0", install: func(context.Context, func(int64, int64)) error {
		return errors.New("disk full")
	}}
	be := &fakeBackend{check: func(context.Context) (updatecontroller.Release, error) { return rel, nil }}
	ctrl := updatecontroller.New(be, d.post, time.Hour)
	tt, _ := newTester(t, ctrl, 900)
	pump(tt, d, "about page", func() bool { return tt.HasText("检查更新") })
	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	pump(tt, d, "available", func() bool { return tt.HasText("下载 v3.0.0") })
	if err := tt.Click("下载 v3.0.0"); err != nil {
		t.Fatal(err)
	}
	pump(tt, d, "install error", func() bool { return tt.HasText("错误详情") })
	if err := tt.Click("错误详情"); err != nil {
		t.Fatal(err)
	}
	pump(tt, d, "error details dialog", func() bool {
		return tt.HasText("更新错误详情") && tt.HasText("安装更新失败：disk full")
	})
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	pump(tt, d, "dialog closed", func() bool { return !tt.HasText("更新错误详情") })
}

func TestAboutWithoutUpdateController(t *testing.T) {
	tt, d := newTester(t, nil, 900)
	pump(tt, d, "about page", func() bool { return tt.HasText("检查更新") })
	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
}

func TestAboutHeaderStaysWhileScrolling(t *testing.T) {
	tt, d := newTester(t, nil, 400)
	pump(tt, d, "about page", func() bool { return tt.HasText("检查更新") })
	header, ok := tt.Find("关于")
	if !ok {
		t.Fatal("header not found")
	}
	body, ok := tt.Find("查看许可证")
	if !ok {
		t.Fatal("body not found")
	}
	tt.Wheel(ui.Point{X: 600, Y: 300}, 0, 300, false, 0)
	tt.Advance(time.Second)
	headerAfter, ok := tt.Find("关于")
	if !ok || headerAfter.Y != header.Y {
		t.Fatalf("header moved on scroll: before=%+v after=%+v found=%v", header, headerAfter, ok)
	}
	bodyAfter, ok := tt.Find("查看许可证")
	if !ok || bodyAfter.Y >= body.Y {
		t.Fatalf("body did not scroll: before=%+v after=%+v found=%v", body, bodyAfter, ok)
	}
}
