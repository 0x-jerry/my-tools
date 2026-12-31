package window

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/components/nativewindow"
	"my-tools/tools/translate/controller"
)

func frameUntil(t *testing.T, tt *ui.Tester, cond func() bool) {
	t.Helper()
	for range 200 {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatal("condition not met")
}

func TestViewShowsTranslationCardAndOpenMain(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	p := &fakePlatform{area: nativewindow.Rect{Width: 1200, Height: 800}}
	host := &fakeHost{catalog: &fakeCatalog{}}
	rt, ctrl := newRuntime(t, host, p)
	if err := ctrl.TranslateFloating("hello"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for ctrl.Floating().Phase != controller.FloatingDone && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	tt := ui.NewTester(func() {
		components.Install(ui.Current())
		View(rt)
	}, WindowWidth, WindowHeight)
	frameUntil(t, tt, func() bool { return tt.HasText("translated:hello") })
	if !tt.HasText("hello") || !tt.HasText("待翻译文本") || !tt.HasText("译文") || !tt.HasText("源语言") || !tt.HasText("目标语言") || !tt.HasText("翻译") {
		t.Fatalf("texts = %v", tt.Texts())
	}
	if err := tt.Click("打开翻译主页"); err != nil {
		t.Fatal(err)
	}
	if host.openedCount() != 1 {
		t.Fatalf("opened = %d", host.openedCount())
	}
}

func TestViewShowsTooLongError(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	rt, ctrl := newRuntime(t, &fakeHost{catalog: &fakeCatalog{}}, &fakePlatform{area: nativewindow.Rect{Width: 1200, Height: 800}})
	long := strings.Repeat("a", controller.MaxInputRunes+1)
	if err := ctrl.TranslateFloating(long); err == nil {
		t.Fatal("oversize text accepted")
	}
	tt := ui.NewTester(func() {
		components.Install(ui.Current())
		View(rt)
	}, WindowWidth, WindowHeight)
	frameUntil(t, tt, func() bool { return tt.HasText("文字不能超过 10000 个字符。") })
	if tt.HasText(long) {
		t.Fatal("oversize source rendered")
	}
}

func TestViewTogglesPin(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	p := &fakePlatform{area: nativewindow.Rect{Width: 1200, Height: 800}}
	rt, ctrl := newRuntime(t, &fakeHost{catalog: &fakeCatalog{}}, p)
	if err := rt.Open("hello"); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func() {
		components.Install(ui.Current())
		View(rt)
	}, WindowWidth, WindowHeight)
	frameUntil(t, tt, func() bool { return tt.HasText("置顶悬浮窗") })
	if err := tt.Click("置顶悬浮窗"); err != nil {
		t.Fatal(err)
	}
	if !ctrl.Snapshot().Settings.PinFloating || !p.windows[0].isTop() {
		t.Fatal("pin not enabled")
	}
	frameUntil(t, tt, func() bool { return tt.HasText("取消置顶悬浮窗") })
	if err := tt.Click("取消置顶悬浮窗"); err != nil {
		t.Fatal(err)
	}
	if ctrl.Snapshot().Settings.PinFloating || p.windows[0].isTop() {
		t.Fatal("pin not disabled")
	}
}
