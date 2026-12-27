package theme

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestInstallAnimatesThemeChange(t *testing.T) {
	var ctx *ui.Context
	tt := ui.NewTester(func() {
		ctx = ui.Current()
		Install(ctx)
		ui.Column().Style(style.Of(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Background(style.Palette.Background),
			style.TextColor(style.Palette.Text),
		)).Children(func() {
			ui.Text("内容").Style(style.Of(style.TextColor(style.Palette.Text)))
		})
	}, 200, 100)
	t.Cleanup(tt.Close)
	tt.Frame()
	if tt.Animating() {
		t.Fatal("startup theme installation should not animate")
	}
	light := ctx.Theme()
	if light.Background != LightTheme().Background {
		t.Fatalf("initial background = %v, want %v", light.Background, LightTheme().Background)
	}
	tt.SetDark(true)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("theme change should animate")
	}
	tt.Advance(100 * time.Millisecond)
	mid := ctx.Theme().Background
	if mid == LightTheme().Background || mid == DarkTheme().Background {
		t.Fatalf("midway background should be between themes, got %v", mid)
	}
	tt.Advance(2 * time.Second)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("theme transition should settle")
	}
	dark := ctx.Theme()
	if !dark.Dark || dark.Background != DarkTheme().Background {
		t.Fatalf("final theme = %+v, want dark background %v", dark, DarkTheme().Background)
	}
}
