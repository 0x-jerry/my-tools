package animatedicon

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/icons"
)

func iconBounds(tt *ui.Tester) (ui.Rect, bool) {
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleImage && a.Name == "图标" {
			return a.UnclippedBounds, true
		}
	}
	return ui.Rect{}, false
}

func center(r ui.Rect) ui.Point {
	return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func effectHarness(effect Effect, hovered *ui.Signal[bool]) func() {
	return func() {
		ui.Row().Group().Label("触发").OnHover(hovered.Set).Style(style.Of(
			style.Width(200),
			style.Height(40),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Gap(10),
		)).Children(func() {
			AnimatedIcon(Props{
				Icon:    icons.Home,
				Label:   "图标",
				Size:    20,
				Effect:  effect,
				Hovered: hovered.Get,
			})
			ui.Text("菜单文字")
		})
	}
}

func TestScaleEffectPulsesAroundCenterAndKeepsLayout(t *testing.T) {
	hovered := ui.NewSignal(false)
	tt := ui.NewTester(effectHarness(Scale, hovered), 300, 120)
	before, ok := tt.Find("菜单文字")
	if !ok {
		t.Fatal("label not found")
	}
	if tt.Animating() {
		t.Fatal("idle before hover")
	}
	start, ok := iconBounds(tt)
	if !ok || start.W != 20 || start.H != 20 {
		t.Fatalf("initial icon bounds = %+v, found=%v", start, ok)
	}
	if err := tt.Hover("触发"); err != nil {
		t.Fatal(err)
	}
	if !tt.Animating() {
		t.Fatal("hover should start the scale effect")
	}
	tt.Advance(100 * time.Millisecond)
	peak, ok := iconBounds(tt)
	if !ok || peak.W <= start.W || peak.H <= start.H {
		t.Fatalf("icon did not grow: %+v -> %+v", start, peak)
	}
	sc, pc := center(start), center(peak)
	if abs32(sc.X-pc.X) > 0.05 || abs32(sc.Y-pc.Y) > 0.05 {
		t.Fatalf("icon did not scale around its center: %+v -> %+v", sc, pc)
	}
	tt.Advance(2 * time.Second)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("scale effect should settle")
	}
	after, _ := tt.Find("菜单文字")
	if before != after {
		t.Fatalf("label moved: %+v -> %+v", before, after)
	}
	end, ok := iconBounds(tt)
	if !ok || end.W != start.W || end.H != start.H {
		t.Fatalf("icon did not shrink back: %+v -> %+v", start, end)
	}
	tt.MoveTo(ui.Point{X: 280, Y: 100})
	if tt.Animating() {
		t.Fatal("leaving hover should not animate again")
	}
}

func TestRotateEffectTiltsAndReplays(t *testing.T) {
	hovered := ui.NewSignal(false)
	tt := ui.NewTester(effectHarness(Rotate, hovered), 300, 120)
	start, ok := iconBounds(tt)
	if !ok {
		t.Fatal("icon not found")
	}
	if err := tt.Hover("触发"); err != nil {
		t.Fatal(err)
	}
	if !tt.Animating() {
		t.Fatal("hover should start the rotate effect")
	}
	tt.Advance(160 * time.Millisecond)
	mid, ok := iconBounds(tt)
	if !ok || mid.W <= start.W || mid.H <= start.H {
		t.Fatalf("icon did not tilt mid-animation: %+v -> %+v", start, mid)
	}
	sc, mc := center(start), center(mid)
	if abs32(sc.X-mc.X) > 0.05 || abs32(sc.Y-mc.Y) > 0.05 {
		t.Fatalf("icon did not rotate around its center: %+v -> %+v", sc, mc)
	}
	tt.Advance(2 * time.Second)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("rotate effect should settle")
	}
	end, _ := iconBounds(tt)
	if end.W <= start.W || end.H <= start.H {
		t.Fatalf("icon did not stay tilted: %+v -> %+v", start, end)
	}

	tt.MoveTo(ui.Point{X: 280, Y: 100})
	if err := tt.Hover("触发"); err != nil {
		t.Fatal(err)
	}
	if !tt.Animating() {
		t.Fatal("hover should replay the rotate effect")
	}
	tt.Advance(2 * time.Second)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("replayed rotate effect should settle")
	}
	end, _ = iconBounds(tt)
	if end.W <= start.W || end.H <= start.H {
		t.Fatalf("icon did not stay tilted after replay: %+v -> %+v", start, end)
	}
}

func TestShakeEffectRocksBothWaysAndSettles(t *testing.T) {
	hovered := ui.NewSignal(false)
	tt := ui.NewTester(effectHarness(Shake, hovered), 300, 120)
	start, ok := iconBounds(tt)
	if !ok {
		t.Fatal("icon not found")
	}
	if err := tt.Hover("触发"); err != nil {
		t.Fatal(err)
	}
	if !tt.Animating() {
		t.Fatal("hover should start the shake effect")
	}
	tt.Advance(70 * time.Millisecond)
	right, ok := iconBounds(tt)
	if !ok || right.W <= start.W || right.H <= start.H {
		t.Fatalf("icon did not rock to one side: %+v -> %+v", start, right)
	}
	sc, rc := center(start), center(right)
	if abs32(sc.X-rc.X) > 0.05 || abs32(sc.Y-rc.Y) > 0.05 {
		t.Fatalf("icon did not shake around its center: %+v -> %+v", sc, rc)
	}
	tt.Advance(90 * time.Millisecond)
	left, ok := iconBounds(tt)
	if !ok || left.W <= start.W || left.H <= start.H {
		t.Fatalf("icon did not rock to the other side: %+v -> %+v", start, left)
	}
	tt.Advance(2 * time.Second)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("shake effect should settle")
	}
	end, _ := iconBounds(tt)
	if abs32(end.W-start.W) > 0.05 || abs32(end.H-start.H) > 0.05 {
		t.Fatalf("icon did not straighten: %+v -> %+v", start, end)
	}
}

func TestNudgeEffectSlidesRightAndReturns(t *testing.T) {
	hovered := ui.NewSignal(false)
	tt := ui.NewTester(effectHarness(Nudge, hovered), 300, 120)
	start, ok := iconBounds(tt)
	if !ok {
		t.Fatal("icon not found")
	}
	if err := tt.Hover("触发"); err != nil {
		t.Fatal(err)
	}
	if !tt.Animating() {
		t.Fatal("hover should start the nudge effect")
	}
	tt.Advance(2 * time.Second)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("nudge effect should settle")
	}
	right, ok := iconBounds(tt)
	if !ok || right.X <= start.X || abs32((right.X-start.X)-nudgeDistance) > 0.05 {
		t.Fatalf("icon did not nudge right: %+v -> %+v", start, right)
	}
	if abs32(right.Y-start.Y) > 0.05 || abs32(right.W-start.W) > 0.05 || abs32(right.H-start.H) > 0.05 {
		t.Fatalf("nudge changed more than X: %+v -> %+v", start, right)
	}
	tt.MoveTo(ui.Point{X: 280, Y: 100})
	if !tt.Animating() {
		t.Fatal("leaving hover should return the icon")
	}
	tt.Advance(2 * time.Second)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("return nudge should settle")
	}
	end, _ := iconBounds(tt)
	if abs32(end.X-start.X) > 0.05 || abs32(end.Y-start.Y) > 0.05 {
		t.Fatalf("icon did not return: %+v -> %+v", start, end)
	}
}

func TestReduceMotionJumpsEffect(t *testing.T) {
	for _, effect := range []Effect{Scale, Rotate, Shake, Nudge} {
		hovered := ui.NewSignal(false)
		tt := ui.NewTester(effectHarness(effect, hovered), 300, 120)
		tt.SetReduceMotion(true)
		start, _ := iconBounds(tt)
		if err := tt.Hover("触发"); err != nil {
			t.Fatal(err)
		}
		if tt.Animating() {
			t.Fatalf("effect %v: reduced motion should not animate", effect)
		}
		end, _ := iconBounds(tt)
		if effect == Rotate {
			if end.W <= start.W || end.H <= start.H {
				t.Fatalf("effect %v: reduced motion did not jump to tilted: %+v -> %+v", effect, start, end)
			}
			continue
		}
		if effect == Nudge {
			if abs32((end.X-start.X)-nudgeDistance) > 0.05 || abs32(end.Y-start.Y) > 0.05 {
				t.Fatalf("effect %v: reduced motion did not jump right: %+v -> %+v", effect, start, end)
			}
			continue
		}
		if abs32(end.W-start.W) > 0.05 || abs32(end.H-start.H) > 0.05 {
			t.Fatalf("effect %v: reduced motion changed bounds: %+v -> %+v", effect, start, end)
		}
	}
}

func TestResolveEffect(t *testing.T) {
	cases := []struct {
		name   string
		icon   *ui.SVG
		effect Effect
		want   Effect
	}{
		{"settings defaults to rotate", icons.Settings, "", Rotate},
		{"about defaults to shake", icons.Info, "", Shake},
		{"other defaults to scale", icons.Home, "", Scale},
		{"explicit effect wins", icons.Settings, Scale, Scale},
	}
	for _, tc := range cases {
		if got := resolveEffect(tc.icon, tc.effect); got != tc.want {
			t.Errorf("%s: resolveEffect = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestCustomAnimationTakesPrecedence(t *testing.T) {
	hovered := ui.NewSignal(false)
	view := func() {
		ui.Row().Group().Label("触发").OnHover(hovered.Set).Style(style.Of(
			style.Width(200),
			style.Height(40),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Gap(10),
		)).Children(func() {
			AnimatedIcon(Props{
				Icon:    icons.LayoutGridCircles,
				Label:   "图标",
				Size:    20,
				Effect:  Shake,
				Hovered: hovered.Get,
			})
			ui.Text("菜单文字")
		})
	}
	tt := ui.NewTester(view, 300, 120)
	before, ok := tt.Find("菜单文字")
	if !ok {
		t.Fatal("label not found")
	}
	start, ok := iconBounds(tt)
	if !ok || start.W != 20 || start.H != 20 {
		t.Fatalf("initial icon bounds = %+v, found=%v", start, ok)
	}
	if err := tt.Hover("触发"); err != nil {
		t.Fatal(err)
	}
	if !tt.Animating() {
		t.Fatal("hover should start the custom animation")
	}
	tt.Advance(250 * time.Millisecond)
	if !tt.Animating() {
		t.Fatal("custom animation should still run after generic effects finish")
	}
	tt.Advance(2 * time.Second)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("custom animation should settle")
	}
	after, _ := tt.Find("菜单文字")
	if before != after {
		t.Fatalf("label moved: %+v -> %+v", before, after)
	}
	end, ok := iconBounds(tt)
	if !ok || end.W != start.W || end.H != start.H {
		t.Fatalf("icon slot changed: %+v -> %+v", start, end)
	}
}

func TestCustomAnimationLookup(t *testing.T) {
	if _, ok := icons.CustomAnimationFor(icons.LayoutGridCircles); !ok {
		t.Fatal("LayoutGridCircles should have a custom animation")
	}
	if _, ok := icons.CustomAnimationFor(icons.Mic); !ok {
		t.Fatal("Mic should have a custom animation")
	}
	if _, ok := icons.CustomAnimationFor(icons.Home); ok {
		t.Fatal("Home should not have a custom animation")
	}
}

func TestMicCustomAnimationFillsAndVanishesTwice(t *testing.T) {
	hovered := ui.NewSignal(false)
	view := func() {
		ui.Row().Label("触发").OnHover(hovered.Set).Children(func() {
			AnimatedIcon(Props{
				Icon:    icons.Mic,
				Label:   "图标",
				Size:    20,
				Hovered: hovered.Get,
			})
		})
	}
	tt := ui.NewTester(view, 120, 80)
	start, ok := iconBounds(tt)
	if !ok || start.W != 20 || start.H != 20 {
		t.Fatalf("initial icon bounds = %+v, found=%v", start, ok)
	}
	if err := tt.Hover("触发"); err != nil {
		t.Fatal(err)
	}
	if !tt.Animating() {
		t.Fatal("hover should start the mic animation")
	}
	tt.Advance(600 * time.Millisecond)
	if !tt.Animating() {
		t.Fatal("mic should play the second fill cycle")
	}
	tt.Advance(2 * time.Second)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("mic animation should settle")
	}
	end, ok := iconBounds(tt)
	if !ok || end.W != start.W || end.H != start.H {
		t.Fatalf("mic slot changed: %+v -> %+v", start, end)
	}
}

func TestCustomAnimationReduceMotion(t *testing.T) {
	hovered := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Row().Label("触发").OnHover(hovered.Set).Children(func() {
			AnimatedIcon(Props{
				Icon:    icons.LayoutGridCircles,
				Label:   "图标",
				Size:    20,
				Hovered: hovered.Get,
			})
		})
	}, 120, 80)
	tt.SetReduceMotion(true)
	if err := tt.Hover("触发"); err != nil {
		t.Fatal(err)
	}
	if tt.Animating() {
		t.Fatal("reduced motion should not animate the custom animation")
	}
}
