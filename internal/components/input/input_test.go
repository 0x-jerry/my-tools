package input

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

func near(a, b ui.Rect) bool {
	diff := func(x, y float32) bool {
		if x > y {
			return x-y < 0.5
		}
		return y-x < 0.5
	}
	return diff(a.X, b.X) && diff(a.Y, b.Y) && diff(a.W, b.W) && diff(a.H, b.H)
}

func waitInputUI(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for i := 0; i < 10000; i++ {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestSegmentedSliderMovesToSelectedOption(t *testing.T) {
	value := ui.NewSignal("a")
	view := func() {
		ui.Themed(theme.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			Segmented(SegmentedProps{
				Value: value,
				Label: "分段选择",
				Options: []SegmentedOption{
					{Value: "a", Label: "第一"},
					{Value: "b", Label: "第二"},
					{Value: "c", Label: "第三"},
				},
			})
		})
	}
	tt := ui.NewTester(view, 400, 120)
	waitInputUI(t, tt, "slider on first segment", func() bool {
		slider, ok1 := tt.Find("分段选中背景")
		first, ok2 := tt.Find("第一")
		return ok1 && ok2 && near(slider, first)
	})
	if err := tt.Click("第二"); err != nil {
		t.Fatal(err)
	}
	waitInputUI(t, tt, "second value", func() bool { return value.Get() == "b" })
	if !tt.Animating() {
		t.Fatal("slider should animate to the selected segment")
	}
	tt.Advance(2 * time.Second)
	slider, ok1 := tt.Find("分段选中背景")
	second, ok2 := tt.Find("第二")
	if !ok1 || !ok2 || !near(slider, second) {
		t.Fatalf("slider did not settle on second segment: slider=%+v second=%+v", slider, second)
	}
}
