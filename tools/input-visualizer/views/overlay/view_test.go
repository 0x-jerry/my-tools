package overlay

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/components/inputvisual"
	"my-tools/tools/input-visualizer/controller"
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
	return ui.NewTester(view, overlayWidth, overlayHeight)
}

func hasImage(tt *ui.Tester, label string) bool {
	_, ok := tt.AccessByRole(ui.RoleImage, label)
	return ok
}

func TestOverlayViewRendersKeyboardAndMouseTogether(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	items := []keyItem{
		{Label: input.KeyLabel{Special: input.SpecialCtrlLeft}, Width: 100, Pressed: true},
		{Label: input.KeyLabel{Special: input.SpecialSpace}, Width: 100, Pressed: true},
		{Label: input.KeyLabel{Text: "A"}, Width: 40, Pressed: true},
	}
	state := newOverlayState()
	state.Set(overlayView{
		Keys:  items,
		Mouse: &inputvisual.MouseIconState{Right: true},
	})
	tt := newViewTester(t, func() { OverlayView(state) })
	waitOverlay(t, tt, "combined labels", func() bool {
		return tt.HasText("Ctrl") && tt.HasText("空格") && tt.HasText("A") && hasImage(tt, "右键")
	})
	state.Set(overlayView{
		Keys:  items,
		Mouse: &inputvisual.MouseIconState{Scrolling: true, Scroll: inputvisual.ScrollLeft},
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
	})
	waitOverlay(t, tt, "left click", func() bool { return hasImage(tt, "左键") })
}

func TestOverlayViewKeepsMouseVisibleWhenIdle(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	state := newOverlayState()
	state.Set(overlayView{
		Mouse:    &inputvisual.MouseIconState{},
		Position: controller.PositionRight,
	})
	tt := newViewTester(t, func() { OverlayView(state) })
	waitOverlay(t, tt, "idle mouse", func() bool { return hasImage(tt, "鼠标") })
	state.Set(overlayView{
		Mouse:    &inputvisual.MouseIconState{Left: true},
		Position: controller.PositionRight,
	})
	waitOverlay(t, tt, "pressed mouse", func() bool { return hasImage(tt, "左键") })
	state.Set(overlayView{
		Mouse:    &inputvisual.MouseIconState{},
		Position: controller.PositionRight,
	})
	waitOverlay(t, tt, "released mouse", func() bool { return hasImage(tt, "鼠标") })
	if !state.mouse.Peek().Active {
		t.Fatal("mouse became inactive while idle")
	}
}

func countNonBackground(img *image.RGBA, x0, y0, x1, y1 int) int {
	bg := [4]uint8{img.Pix[0], img.Pix[1], img.Pix[2], img.Pix[3]}
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			i := y*img.Stride + x*4
			if img.Pix[i] != bg[0] || img.Pix[i+1] != bg[1] || img.Pix[i+2] != bg[2] || img.Pix[i+3] != bg[3] {
				n++
			}
		}
	}
	return n
}

func regionDiff(a, b *image.RGBA, x0, y0, x1, y1 int) int {
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			i := y*a.Stride + x*4
			if a.Pix[i] != b.Pix[i] || a.Pix[i+1] != b.Pix[i+1] || a.Pix[i+2] != b.Pix[i+2] || a.Pix[i+3] != b.Pix[i+3] {
				n++
			}
		}
	}
	return n
}

func countPixels(img *image.RGBA, y0, y1 int, match func(r, g, b uint8) bool) int {
	n := 0
	for y := y0; y < y1; y++ {
		for x := range img.Bounds().Dx() {
			c := img.RGBAAt(x, y)
			if match(c.R, c.G, c.B) {
				n++
			}
		}
	}
	return n
}

func TestOverlayViewColorsUpdateLive(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	state := newOverlayState()
	state.Set(overlayView{
		Keys:           []keyItem{{ID: 1, Label: input.KeyLabel{Text: "A"}, Width: 40, Pressed: true}},
		Mouse:          &inputvisual.MouseIconState{Left: true},
		Position:       controller.PositionBottom,
		HighlightColor: "#22c55e",
	})
	tt := newViewTester(t, func() { OverlayView(state) })
	waitOverlay(t, tt, "colored visuals", func() bool {
		return tt.HasText("A") && hasImage(tt, "左键")
	})
	tt.Advance(400 * time.Millisecond)
	state.SetColor("#ef4444")
	red := func(r, g, b uint8) bool { return r > g+40 && r > b+40 }
	waitOverlay(t, tt, "red visuals", func() bool {
		img := tt.Image()
		return countPixels(img, 0, 84, red) > 0 && countPixels(img, 84, 130, red) > 0
	})
}

func TestOverlayViewKeycapExitDoesNotAffectOthers(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	items := []keyItem{
		{ID: 1, Label: input.KeyLabel{Text: "A"}, Width: 40},
		{ID: 2, Label: input.KeyLabel{Text: "B"}, Width: 40},
	}
	mouse := &inputvisual.MouseIconState{Left: true}
	state := newOverlayState()
	state.Set(overlayView{Keys: items, Mouse: mouse, Position: controller.PositionRight})
	tt := newViewTester(t, func() { OverlayView(state) })
	waitOverlay(t, tt, "initial keys and mouse", func() bool {
		return tt.HasText("A") && tt.HasText("B") && hasImage(tt, "左键")
	})
	tt.Advance(400 * time.Millisecond)
	base := tt.Image()
	state.Set(overlayView{Keys: items[1:], Mouse: mouse, Position: controller.PositionRight})
	tt.Advance(80 * time.Millisecond)
	during := tt.Image()
	if n := regionDiff(base, during, 556, 86, 600, 130); n != 0 {
		t.Fatalf("remaining keycap changed while sibling left: %d pixels", n)
	}
	if n := regionDiff(base, during, 540, 0, 600, 84); n != 0 {
		t.Fatalf("mouse changed while keycap left: %d pixels", n)
	}
	if countNonBackground(during, 505, 84, 556, 130) == 0 {
		t.Fatal("leaving keycap is not visible during exit")
	}
	if n := regionDiff(base, during, 505, 84, 556, 130); n == 0 {
		t.Fatal("leaving keycap did not animate")
	}
	tt.Advance(400 * time.Millisecond)
	settled := tt.Image()
	if countNonBackground(settled, 505, 84, 556, 130) != 0 || tt.HasText("A") || !tt.HasText("B") {
		t.Fatal("leaving keycap was not removed after its exit")
	}
	state.Set(overlayView{Keys: items[1:], Mouse: &inputvisual.MouseIconState{Right: true}, Position: controller.PositionRight})
	waitOverlay(t, tt, "mouse right click", func() bool { return hasImage(tt, "右键") })
	tt.Advance(60 * time.Millisecond)
	clicked := tt.Image()
	if n := regionDiff(settled, clicked, 556, 86, 600, 130); n != 0 {
		t.Fatalf("keycap changed while mouse clicked: %d pixels", n)
	}
	if n := regionDiff(settled, clicked, 540, 0, 600, 84); n == 0 {
		t.Fatal("mouse did not animate on state change")
	}
}

func TestOverlayViewUpdatesRepeatCountInPlace(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	item := keyItem{ID: 1, Label: input.KeyLabel{Text: "A"}, Width: 40, Count: 2}
	state := newOverlayState()
	state.Set(overlayView{Keys: []keyItem{item}})
	tt := newViewTester(t, func() { OverlayView(state) })
	waitOverlay(t, tt, "repeat count", func() bool { return tt.HasText("A") && tt.HasText("× 2") })
	item.Count = 3
	state.Set(overlayView{Keys: []keyItem{item}})
	waitOverlay(t, tt, "updated repeat count", func() bool {
		return tt.HasText("× 3") && !tt.HasText("× 2")
	})
	if len(state.keys.Peek()) != 1 {
		t.Fatalf("count update changed key rows: %+v", state.keys.Peek())
	}
}

func leftInkX(img *image.RGBA, x0, y0, x1, y1 int) int {
	bg := img.RGBAAt(0, 0)
	for x := x0; x < x1; x++ {
		for y := y0; y < y1; y++ {
			if img.RGBAAt(x, y) != bg {
				return x
			}
		}
	}
	return -1
}

func TestOverlayViewKeycapsGlideWhenRowChanges(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	items := []keyItem{
		{ID: 1, Label: input.KeyLabel{Text: "A"}, Width: 40},
		{ID: 2, Label: input.KeyLabel{Text: "B"}, Width: 40},
	}
	state := newOverlayState()
	state.Set(overlayView{Keys: items, Position: controller.PositionRight})
	tt := newViewTester(t, func() { OverlayView(state) })
	waitOverlay(t, tt, "two keycaps", func() bool { return tt.HasText("A") && tt.HasText("B") })
	tt.Advance(400 * time.Millisecond)
	top := mouseIconHeight + rowGap
	start := leftInkX(tt.Image(), 0, top, 557, overlayHeight)
	if start < 0 {
		t.Fatal("no keycap ink before adding a key")
	}
	items = append(items, keyItem{ID: 3, Label: input.KeyLabel{Text: "C"}, Width: 40})
	state.Set(overlayView{Keys: items, Position: controller.PositionRight})
	tt.Frame()
	if moved := leftInkX(tt.Image(), 0, top, 557, overlayHeight); moved != start {
		t.Fatalf("keycap jumped on the first frame: %d -> %d", start, moved)
	}
	tt.Advance(80 * time.Millisecond)
	mid := leftInkX(tt.Image(), 0, top, 557, overlayHeight)
	tt.Advance(300 * time.Millisecond)
	end := leftInkX(tt.Image(), 0, top, 557, overlayHeight)
	if mid >= start || mid <= end {
		t.Fatalf("keycap did not glide: start=%d mid=%d end=%d", start, mid, end)
	}
	if end != start-46 {
		t.Fatalf("keycap settled at %d, want %d", end, start-46)
	}
}

func TestOverlayViewLastKeycapExitPlaysFully(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	item := keyItem{ID: 1, Label: input.KeyLabel{Text: "A"}, Width: 40}
	state := newOverlayState()
	state.Set(overlayView{Keys: []keyItem{item}, Position: controller.PositionLeft})
	tt := newViewTester(t, func() { OverlayView(state) })
	waitOverlay(t, tt, "single keycap", func() bool { return tt.HasText("A") })
	tt.Advance(400 * time.Millisecond)
	top := mouseIconHeight + rowGap
	state.Set(overlayView{Position: controller.PositionLeft})
	tt.Advance(80 * time.Millisecond)
	img := tt.Image()
	if countNonBackground(img, 0, top, 40, top+keyHeight) == 0 {
		t.Fatal("last keycap disappeared before its exit finished")
	}
	if countNonBackground(img, 0, top, 40, top+keyHeight/2) == 0 {
		t.Fatal("last keycap was clipped during exit")
	}
	tt.Advance(400 * time.Millisecond)
	if countNonBackground(tt.Image(), 0, top, 40, top+keyHeight) != 0 || tt.HasText("A") {
		t.Fatal("last keycap was not removed after its exit")
	}
}

func TestOverlayViewLeavesKeycapInPlaceWithoutReuse(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	items := make([]keyItem, 0, 11)
	ids := map[string]uint64{}
	for i := 1; i <= 10; i++ {
		label := string(rune('A' + i - 1))
		items = append(items, keyItem{ID: i, Label: input.KeyLabel{Text: label}, Width: 40})
	}
	state := newOverlayState()
	state.Set(overlayView{Keys: items, Position: controller.PositionRight})
	tt := newViewTester(t, func() { OverlayView(state) })
	waitOverlay(t, tt, "ten keycaps", func() bool { return tt.HasText("J") })
	tt.Advance(400 * time.Millisecond)
	top := mouseIconHeight + rowGap
	start := leftInkX(tt.Image(), 0, top, overlayWidth, overlayHeight)
	for i := 1; i <= 10; i++ {
		label := string(rune('A' + i - 1))
		info, ok := tt.AccessNamed(label)
		if !ok {
			t.Fatalf("missing keycap %s", label)
		}
		ids[label] = info.ID
	}
	items = append(items[1:], keyItem{ID: 11, Label: input.KeyLabel{Text: "K"}, Width: 40})
	state.Set(overlayView{Keys: items, Position: controller.PositionRight})
	tt.Frame()
	for i := 2; i <= 10; i++ {
		label := string(rune('A' + i - 1))
		info, ok := tt.AccessNamed(label)
		if !ok {
			t.Fatalf("missing kept keycap %s", label)
		}
		if info.ID != ids[label] {
			t.Fatalf("keycap %s was reused: node %d -> %d", label, ids[label], info.ID)
		}
	}
	k, ok := tt.AccessNamed("K")
	if !ok {
		t.Fatal("missing new keycap K")
	}
	for label, id := range ids {
		if k.ID == id {
			t.Fatalf("new keycap K reused node of %s: %d", label, k.ID)
		}
	}
	if moved := leftInkX(tt.Image(), 0, top, overlayWidth, overlayHeight); moved != start {
		t.Fatalf("leaving keycap moved from %d to %d", start, moved)
	}
	tt.Advance(80 * time.Millisecond)
	if moved := leftInkX(tt.Image(), 0, top, overlayWidth, overlayHeight); moved != start {
		t.Fatalf("leaving keycap moved during exit: %d -> %d", start, moved)
	}
	tt.Advance(300 * time.Millisecond)
	waitOverlay(t, tt, "new last keycap", func() bool {
		return !tt.HasText("A") && tt.HasText("B") && tt.HasText("K")
	})
}
