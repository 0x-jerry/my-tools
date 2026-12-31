package content

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/screen-recorder/controller"
	"my-tools/tools/screen-recorder/region"
)

func newPageTester(t *testing.T, ctrl *controller.Controller) *ui.Tester {
	t.Helper()
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			Page(ctrl, nil)()
		})
	}
	return ui.NewTester(view, 1000, 1800)
}

func waitUI(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for range 3000 {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
}

func newAttachedController(t *testing.T) (*controller.Controller, <-chan controller.Command) {
	t.Helper()
	ctrl, err := controller.New(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	cmds, detach := ctrl.AttachRuntime()
	ctrl.SetSources([]region.Display{
		{ID: 1, Bounds: region.Rect{Width: 1920, Height: 1080}, Work: region.Rect{Width: 1920, Height: 1040}, Scale: 1},
		{ID: 2, Bounds: region.Rect{X: 1920, Width: 1280, Height: 720}, Work: region.Rect{X: 1920, Width: 1280, Height: 720}, Scale: 1},
	}, []controller.Window{{ID: 42, Title: "Notes", App: "editor"}})
	t.Cleanup(func() {
		detach()
		_ = ctrl.Close()
	})
	return ctrl, cmds
}

func drainCommand(t *testing.T, cmds <-chan controller.Command, kind controller.CommandKind) controller.Command {
	t.Helper()
	for {
		select {
		case cmd := <-cmds:
			if cmd.Kind == kind {
				return cmd
			}
		default:
			t.Fatalf("no command %d in channel", kind)
		}
	}
}

func TestPageWindowRecordingAndSettings(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	ctrl, cmds := newAttachedController(t)
	tt := newPageTester(t, ctrl)
	waitUI(t, tt, "initial page", func() bool {
		return tt.HasText("录屏") && tt.HasText("录制来源") && tt.HasText("显示器 1") && tt.HasText("未录制")
	})
	if err := tt.Click("帧率"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "frame rate options", func() bool { return tt.HasText("60 帧/秒") })
	if err := tt.Click("60 帧/秒"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "frame rate saved", func() bool { return ctrl.Settings().FrameRate == 60 })
	if err := tt.Click("显示鼠标指针"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "cursor saved", func() bool { return !ctrl.Settings().ShowCursor })

	if err := tt.Click("来源类型"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "source options", func() bool { return tt.HasExactText("窗口") })
	if err := tt.Click("窗口"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "window selected", func() bool { return tt.HasText("Notes") })
	if err := tt.Click("开始录制"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "starting", func() bool {
		return ctrl.Snapshot().Phase == controller.PhaseStarting && tt.HasText("准备录制…") && tt.HasText("停止录制")
	})
	cmd := drainCommand(t, cmds, controller.CommandStart)
	if cmd.Request.Source.Kind != controller.SourceWindow || cmd.Request.Source.WindowID != 42 {
		t.Fatalf("start request = %+v", cmd.Request)
	}
	if cmd.Request.Settings.FrameRate != 60 || cmd.Request.Settings.ShowCursor {
		t.Fatalf("start settings = %+v", cmd.Request.Settings)
	}
	ctrl.MarkRecording(cmd.Request.Gen, `C:\Videos\out.mp4`)
	waitUI(t, tt, "recording", func() bool {
		return tt.HasText("正在录制") && tt.HasText(`C:\Videos\out.mp4`)
	})
	if err := tt.Click("停止录制"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "finalizing", func() bool {
		return ctrl.Snapshot().Phase == controller.PhaseFinalizing && tt.HasText("正在保存…")
	})
	drainCommand(t, cmds, controller.CommandStop)
	ctrl.Finish(cmd.Request.Gen, `C:\Videos\out.mp4`, controller.ErrorNone, "")
	waitUI(t, tt, "saved", func() bool {
		return ctrl.Snapshot().Phase == controller.PhaseIdle && tt.HasText("未录制") && tt.HasText(`C:\Videos\out.mp4`)
	})
}

func TestPageRegionFlowAndErrors(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	ctrl, _ := newAttachedController(t)
	tt := newPageTester(t, ctrl)
	waitUI(t, tt, "page", func() bool { return tt.HasText("显示器 1") })
	if err := tt.Click("来源类型"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "source options", func() bool { return tt.HasExactText("局部区域") })
	if err := tt.Click("局部区域"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "region controls", func() bool {
		return tt.HasText("区域所在显示器") && tt.HasText("打开区域框") && tt.HasText("还没有打开局部区域。")
	})
	if err := tt.Click("打开区域框"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "region open", func() bool {
		return ctrl.Snapshot().Region.Open && tt.HasText("区域框已打开，请在悬浮框上开始录制。")
	})

	if err := tt.Click("来源类型"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "source options again", func() bool { return tt.HasExactText("显示器") })
	if err := tt.Click("显示器"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "display selected", func() bool { return tt.HasText("显示器 1") })
	if err := tt.Click("开始录制"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "starting", func() bool { return ctrl.Snapshot().Phase == controller.PhaseStarting })
	ctrl.Finish(ctrl.Gen(), "", controller.ErrorNoFrames, "capture ended before the first frame")
	waitUI(t, tt, "no frame notice", func() bool {
		return tt.HasText("没有捕获到画面：capture ended before the first frame") && tt.HasText("未录制")
	})
	if err := tt.Click("开始录制"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "restart clears error", func() bool {
		return ctrl.Snapshot().Phase == controller.PhaseStarting && !tt.HasText("没有捕获到画面：capture ended before the first frame")
	})
}

func TestPageNotReadyAndLanguage(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	ctrl, err := controller.New(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ctrl.Close() })
	tt := newPageTester(t, ctrl)
	waitUI(t, tt, "not ready", func() bool {
		return tt.HasText("请先在设置中启用此工具并重启应用。")
	})
	ctrl.SetSources([]region.Display{{ID: 1, Bounds: region.Rect{Width: 100, Height: 100}, Work: region.Rect{Width: 100, Height: 100}}}, nil)
	waitUI(t, tt, "not ready still", func() bool {
		return tt.HasText("请先在设置中启用此工具并重启应用。")
	})
	components.SelectLanguage("en")
	waitUI(t, tt, "english", func() bool {
		return tt.HasText("Screen Recorder") && tt.HasText("Enable this tool in Settings and restart the app first.")
	})
}

type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	next   int
	timers map[int]func()
}

func (c *fakeClock) current() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	c.mu.Unlock()
}

func (c *fakeClock) after(_ time.Duration, fn func()) func() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.timers == nil {
		c.timers = map[int]func(){}
	}
	c.next++
	id := c.next
	c.timers[id] = fn
	return func() {
		c.mu.Lock()
		delete(c.timers, id)
		c.mu.Unlock()
	}
}

func (c *fakeClock) fire() {
	c.mu.Lock()
	fns := make([]func(), 0, len(c.timers))
	for id, fn := range c.timers {
		fns = append(fns, fn)
		delete(c.timers, id)
	}
	c.mu.Unlock()
	for _, fn := range fns {
		fn()
	}
}

func TestPageElapsedAndResetRegion(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	ctrl, _ := newAttachedController(t)
	clk := &fakeClock{now: time.Date(2026, 1, 2, 15, 4, 5, 0, time.Local)}
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			pageWithClock(ctrl, nil, pageClock{now: clk.current, after: clk.after})()
		})
	}
	tt := ui.NewTester(view, 1000, 1800)
	waitUI(t, tt, "page", func() bool { return tt.HasText("显示器 1") })
	if err := tt.Click("来源类型"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "source options", func() bool { return tt.HasExactText("局部区域") })
	if err := tt.Click("局部区域"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "region controls", func() bool { return tt.HasText("打开区域框") })
	if err := tt.Click("打开区域框"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "region open", func() bool {
		return ctrl.Snapshot().Region.Open && tt.HasText("重新选择区域")
	})
	if err := ctrl.MoveRegion(20, 10); err != nil {
		t.Fatal(err)
	}
	initial := region.Default(ctrl.Snapshot().Region.Selection.Display)
	if ctrl.Snapshot().Region.Selection.Rect == initial {
		t.Fatal("move did not change region")
	}
	if err := tt.Click("重新选择区域"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "region reset", func() bool {
		return ctrl.Snapshot().Region.Selection.Rect == initial
	})

	if err := tt.Click("来源类型"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "source options again", func() bool { return tt.HasExactText("显示器") })
	if err := tt.Click("显示器"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "display mode", func() bool { return tt.HasText("开始录制") })
	if err := tt.Click("开始录制"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "starting", func() bool { return ctrl.Snapshot().Phase == controller.PhaseStarting })
	gen := ctrl.Gen()
	ctrl.MarkRecording(gen, `C:\Videos\clip.mp4`)
	started := ctrl.Snapshot().StartedAt
	clk.mu.Lock()
	clk.now = started
	clk.mu.Unlock()
	waitUI(t, tt, "elapsed zero", func() bool { return tt.HasText("正在录制 · 00:00") })
	clk.advance(5 * time.Second)
	clk.fire()
	waitUI(t, tt, "elapsed five", func() bool { return tt.HasText("正在录制 · 00:05") })
	ctrl.Finish(gen, `C:\Videos\clip.mp4`, controller.ErrorNone, "")
	waitUI(t, tt, "elapsed cleared", func() bool {
		return tt.HasText("未录制") && !tt.HasText("正在录制 · 00:05")
	})
}

func TestPageOpenFolderButton(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	ctrl, _ := newAttachedController(t)
	base := t.TempDir()
	defaultDir := filepath.Join(base, "My Tools")
	ctrl.SetOutputDir(defaultDir)
	var opened []string
	openPath := func(path string) error {
		opened = append(opened, path)
		return nil
	}
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			pageWith(ctrl, nil, pageClock{}, openPath)()
		})
	}
	tt := ui.NewTester(view, 1000, 1800)
	waitUI(t, tt, "folder button", func() bool { return tt.HasExactText("打开文件夹") })
	if err := tt.Click("打开文件夹"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "default folder opened", func() bool {
		if len(opened) != 1 || opened[0] != defaultDir {
			return false
		}
		info, err := os.Stat(defaultDir)
		return err == nil && info.IsDir()
	})

	if err := tt.Click("开始录制"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "starting", func() bool { return ctrl.Snapshot().Phase == controller.PhaseStarting })
	gen := ctrl.Gen()
	savedDir := filepath.Join(base, "Videos")
	if err := os.MkdirAll(savedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	saved := filepath.Join(savedDir, "clip.mp4")
	ctrl.MarkRecording(gen, saved)
	ctrl.Finish(gen, saved, controller.ErrorNone, "")
	waitUI(t, tt, "saved path", func() bool { return tt.HasText(saved) })
	if err := tt.Click("打开文件夹"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "saved folder opened", func() bool {
		return len(opened) == 2 && opened[1] == savedDir
	})
}
