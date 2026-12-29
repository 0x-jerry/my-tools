package theme

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func newTransitionTester(t *testing.T) (*ui.Tester, *ui.Context) {
	t.Helper()
	resetSelection(t)
	var ctx *ui.Context
	tt := ui.NewTester(func() {
		ctx = ui.Current()
		Install(ctx)
		ui.Column().Style(style.Of(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Background(style.Palette.Background),
		)).Children(func() {})
	}, 200, 100)
	t.Cleanup(tt.Close)
	tt.Frame()
	return tt, ctx
}

func TestThemeTransitionRetargetsWithoutReversing(t *testing.T) {
	tt, ctx := newTransitionTester(t)

	Select(IDBeige, IDDark)
	tt.Advance(100 * time.Millisecond)
	Select(IDLight, IDDark)
	tt.Advance(themeFade + 20*time.Millisecond)
	if tt.Animating() {
		t.Fatal("retargeted transition should settle within one fade")
	}
	if got := ctx.Theme().Background; got != LightTheme().Background {
		t.Fatalf("retargeted background = %v, want %v", got, LightTheme().Background)
	}
}

func TestSystemThemeChangeDuringTransitionRetargets(t *testing.T) {
	tt, ctx := newTransitionTester(t)

	Select(IDBeige, IDDark)
	tt.Advance(50 * time.Millisecond)
	tt.SetDark(true)
	tt.Advance(themeFade + 20*time.Millisecond)
	if tt.Animating() {
		t.Fatal("transition to dark should settle within one fade")
	}
	if got := ctx.Theme(); !got.Dark || got.Background != DarkTheme().Background {
		t.Fatalf("system theme change = %+v, want dark %v", got, DarkTheme().Background)
	}
}
