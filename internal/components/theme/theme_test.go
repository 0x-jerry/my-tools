package theme

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestThemeDefinitions(t *testing.T) {
	defs := All()
	if len(defs) != 3 {
		t.Fatalf("themes = %d, want 3", len(defs))
	}
	seen := map[string]bool{}
	for _, def := range defs {
		if def.ID == "" || seen[def.ID] {
			t.Fatalf("invalid theme metadata: %+v", def)
		}
		seen[def.ID] = true
		if got, ok := ByID(def.ID); !ok || got.ID != def.ID {
			t.Fatalf("ByID(%q) = %+v, %v", def.ID, got, ok)
		}
		palette := def.Theme()
		if !palette.Background.IsSet() || !palette.Text.IsSet() || !palette.Accent.IsSet() {
			t.Fatalf("%s palette incomplete", def.ID)
		}
		if palette.Dark != (def.ID == IDDark) {
			t.Fatalf("%s palette dark = %v", def.ID, palette.Dark)
		}
	}
}

func resetSelection(t *testing.T) {
	t.Helper()
	Select(IDLight, IDDark)
	SelectAccentHex("")
	SelectFont("")
	SelectFontSize(DefaultFontSize)
	t.Cleanup(func() {
		Select(IDLight, IDDark)
		SelectAccentHex("")
		SelectFont("")
		SelectFontSize(DefaultFontSize)
	})
}

func TestCardSurfaceDiffersFromSurface(t *testing.T) {
	for _, def := range All() {
		th := def.Theme()
		if cardSurface(th) == th.Resolve(th.Surface) {
			t.Fatalf("%s card surface equals control surface", def.ID)
		}
	}
}

func TestInstallAnimatesThemeChange(t *testing.T) {
	resetSelection(t)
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

func TestFirstThemeSwitchDoesNotFlashTarget(t *testing.T) {
	resetSelection(t)
	var ctx *ui.Context
	var seen []style.Color
	tt := ui.NewTester(func() {
		ctx = ui.Current()
		Install(ctx)
		ui.Watch(func() *ui.Theme { return ctx.Theme() }, func(current, _ *ui.Theme) {
			if current != nil {
				seen = append(seen, current.Background)
			}
		})
		ui.Column().Style(style.Of(
			style.Width(style.Fill),
			style.Height(style.Fill),
		)).Children(func() {
			ui.Button("切换主题").OnClick(func() {
				Select(IDBeige, IDDark)
			})
		})
	}, 200, 100)
	t.Cleanup(tt.Close)
	tt.Frame()
	seen = seen[:0]
	if err := tt.Click("切换主题"); err != nil {
		t.Fatal(err)
	}
	if !tt.Animating() {
		t.Fatal("theme switch should animate")
	}
	if len(seen) == 0 {
		t.Fatal("theme watcher did not see the change")
	}
	if seen[0] == BeigeTheme().Background {
		t.Fatal("theme switch painted the target before fading")
	}
	if seen[0] != LightTheme().Background {
		t.Fatalf("first frame background = %v, want %v", seen[0], LightTheme().Background)
	}
}

func TestInstallBeigeTheme(t *testing.T) {
	resetSelection(t)
	Select(IDBeige, IDDark)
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
	if tt.Animating() {
		t.Fatal("startup beige installation should not animate")
	}
	got := ctx.Theme()
	if got.Dark || got.Background != BeigeTheme().Background {
		t.Fatalf("initial beige theme = %+v", got)
	}
}

func TestBeigeThemeTransitions(t *testing.T) {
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

	Select(IDBeige, IDDark)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("switch to beige should animate")
	}
	tt.Advance(100 * time.Millisecond)
	mid := ctx.Theme().Background
	if mid == LightTheme().Background || mid == BeigeTheme().Background {
		t.Fatalf("midway background should be between light and beige, got %v", mid)
	}
	tt.Advance(2 * time.Second)
	if tt.Animating() {
		t.Fatal("beige transition should settle")
	}
	if got := ctx.Theme(); got.Dark || got.Background != BeigeTheme().Background {
		t.Fatalf("final beige theme = %+v", got)
	}

	Select(IDLight, IDDark)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if got := ctx.Theme(); got.Dark || got.Background != LightTheme().Background {
		t.Fatalf("left beige theme = %+v", got)
	}

	tt.SetDark(true)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if got := ctx.Theme(); !got.Dark || got.Background != DarkTheme().Background {
		t.Fatalf("dark theme = %+v", got)
	}
	tt.SetDark(false)
	Select(IDBeige, IDDark)
	tt.Frame()
	tt.Advance(3 * time.Second)
	if got := ctx.Theme(); got.Dark || got.Background != BeigeTheme().Background {
		t.Fatalf("beige after dark = %+v", got)
	}
}

func TestBeigeTransitionDoesNotFlashTarget(t *testing.T) {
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
	tt.SetDark(true)
	tt.Advance(2 * time.Second)

	Select(IDBeige, IDDark)
	if tt.Animating() {
		t.Fatal("changing the light variant while dark should not animate")
	}
	if got := ctx.Theme().Background; got != DarkTheme().Background {
		t.Fatalf("dark background changed before source switch: %v", got)
	}
	tt.SetDark(false)
	if !tt.Animating() {
		t.Fatal("switching from dark to beige should animate")
	}
	tt.Advance(100 * time.Millisecond)
	if got := ctx.Theme().Background; got == DarkTheme().Background || got == BeigeTheme().Background {
		t.Fatalf("dark to beige midpoint = %v", got)
	}
	tt.Advance(2 * time.Second)
	if got := ctx.Theme().Background; got != BeigeTheme().Background {
		t.Fatalf("final beige background = %v", got)
	}

	tt.SetDark(true)
	Select(IDLight, IDDark)
	if got := ctx.Theme().Background; got == DarkTheme().Background {
		t.Fatalf("beige to dark jumped to target while animating: %v", got)
	}
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if got := ctx.Theme().Background; got == DarkTheme().Background || got == BeigeTheme().Background {
		t.Fatalf("beige to dark midpoint = %v", got)
	}
	tt.Advance(2 * time.Second)
	if got := ctx.Theme().Background; got != DarkTheme().Background {
		t.Fatalf("final dark background = %v", got)
	}
}

func TestBeigeThemeRapidSwitchSettlesOnLatest(t *testing.T) {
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

	Select(IDBeige, IDDark)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	Select(IDLight, IDDark)
	tt.Frame()
	Select(IDBeige, IDDark)
	tt.Frame()
	tt.Advance(3 * time.Second)
	if got := ctx.Theme(); got.Dark || got.Background != BeigeTheme().Background {
		t.Fatalf("rapid switch settled on %+v", got)
	}
}

func TestSelectFontAndSizeUpdatesInstalledTheme(t *testing.T) {
	resetSelection(t)
	var ctx *ui.Context
	tt := ui.NewTester(func() {
		ctx = ui.Current()
		Install(ctx)
		ui.Column().Style(style.Of(
			style.Width(style.Fill),
			style.Height(style.Fill),
		)).Children(func() {
			ui.Text("内容").Style(style.Of(style.FontSize(TextSize(14))))
		})
	}, 200, 100)
	t.Cleanup(tt.Close)
	tt.Frame()
	before, ok := tt.Find("内容")
	if !ok {
		t.Fatal("text not found")
	}
	SelectFont("Inter")
	SelectFontSize(18)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if got := ctx.Theme(); got.Font != "Inter" || got.FontSize != 18 {
		t.Fatalf("theme font = %q/%v, want Inter/18", got.Font, got.FontSize)
	}
	after, ok := tt.Find("内容")
	if !ok || after.H <= before.H {
		t.Fatalf("text did not grow with font size: before=%+v after=%+v", before, after)
	}
	SelectFont("")
	SelectFontSize(DefaultFontSize)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if got := ctx.Theme(); got.Font != "" || got.FontSize != DefaultFontSize {
		t.Fatalf("reset font = %q/%v", got.Font, got.FontSize)
	}
}

func TestInstallCustomAccentColor(t *testing.T) {
	resetSelection(t)
	SelectAccentHex("#ff8787")
	var ctx *ui.Context
	tt := ui.NewTester(func() {
		ctx = ui.Current()
		Install(ctx)
		ui.Column().Style(style.Of(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Background(style.Palette.Accent),
		)).Children(func() {})
	}, 200, 100)
	t.Cleanup(tt.Close)
	tt.Frame()
	want := style.RGB(0xff, 0x87, 0x87)
	if got := ctx.Theme().Accent; got != want {
		t.Fatalf("accent = %v, want %v", got, want)
	}
	SelectAccentHex("")
	tt.Frame()
	tt.Advance(2 * time.Second)
	if got := ctx.Theme().Accent; got == want {
		t.Fatalf("cleared accent stayed %v", got)
	}
}
