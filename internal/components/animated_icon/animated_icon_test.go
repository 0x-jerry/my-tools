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

func TestRotateEffectSpinsFullTurnAndReplays(t *testing.T) {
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
		t.Fatalf("icon did not rotate mid-turn: %+v -> %+v", start, mid)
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
	if abs32(end.W-start.W) > 0.05 || abs32(end.H-start.H) > 0.05 {
		t.Fatalf("icon did not return upright: %+v -> %+v", start, end)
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

func TestReduceMotionJumpsEffect(t *testing.T) {
	for _, effect := range []Effect{Scale, Rotate, Shake} {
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
