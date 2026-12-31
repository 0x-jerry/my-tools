package overlay

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/components/inputvisual"
	"my-tools/tools/input-visualizer/input"
)

func waitOverlay(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for range 2000 {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
}

func newViewTester(t *testing.T, render func()) *ui.Tester {
	t.Helper()
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			render()
		})
	}
	return ui.NewTester(view, 520, 260)
}

func hasImage(tt *ui.Tester, label string) bool {
	_, ok := tt.AccessByRole(ui.RoleImage, label)
	return ok
}

func TestOverlayViewRendersKeyboardAndMouseTogether(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	items := []keyItem{
		{Label: input.KeyLabel{Special: input.SpecialCtrlLeft}, Width: 44, Pressed: true},
		{Label: input.KeyLabel{Special: input.SpecialSpace}, Width: 56, Pressed: true},
		{Label: input.KeyLabel{Text: "A"}, Width: 36, Pressed: true},
	}
	group := keyGroup{Pressed: true, Rows: []keyRow{{Keys: items}}}
	state := newOverlayState()
	state.Set(overlayView{
		Groups: []keyGroup{group},
		Mouse:  &inputvisual.MouseIconState{Right: true},
		Width:  300, Height: 160,
	})
	tt := newViewTester(t, func() { OverlayView(state) })
	waitOverlay(t, tt, "combined labels", func() bool {
		return tt.HasText("Ctrl") && tt.HasText("空格") && tt.HasText("A") && hasImage(tt, "右键")
	})
	state.Set(overlayView{
		Groups: []keyGroup{group},
		Mouse:  &inputvisual.MouseIconState{Scrolling: true, Scroll: inputvisual.ScrollLeft},
		Width:  300, Height: 160,
	})
	waitOverlay(t, tt, "scroll label", func() bool { return hasImage(tt, "向左滚动") })
	components.SelectLanguage("en")
	waitOverlay(t, tt, "english labels", func() bool {
		return tt.HasText("Space") && hasImage(tt, "Scroll left")
	})
}

func TestOverlayViewHiddenWhenEmpty(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	state := newOverlayState()
	tt := newViewTester(t, func() { OverlayView(state) })
	waitOverlay(t, tt, "empty view", func() bool { return len(tt.Texts()) == 0 })
	state.Set(overlayView{
		Mouse: &inputvisual.MouseIconState{Left: true},
		Width: 100, Height: 50,
	})
	waitOverlay(t, tt, "left click", func() bool { return hasImage(tt, "左键") })
}
