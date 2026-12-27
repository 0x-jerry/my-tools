package theme

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const themeFade = 220 * time.Millisecond

func installTheme(c *ui.Context) {
	k := ui.NewAnimated(0, ui.Animation{Duration: themeFade, Ease: ui.EaseInOut})
	var shown, from, to *ui.Theme
	var palettes map[string]*ui.Theme
	var prefs ui.Preferences
	var accent style.Color
	var font string
	var fontSize float32
	var applied Selection
	animating, ready, prefsReady, pairDirty := false, false, false, false

	applyPair := func(sel Selection) {
		light, ok := palettes[sel.Light]
		if !ok {
			light = palettes[IDLight]
		}
		dark, ok := palettes[sel.Dark]
		if !ok {
			dark = palettes[IDDark]
		}
		c.SetThemes(light, dark)
	}

	ui.Watch(func() *ui.Theme { return c.Theme() }, func(current, _ *ui.Theme) {
		if !ready || current == nil || current == shown || animating {
			return
		}
		from, to = shown, current
		animating = true
		c.SetTheme(mixTheme(from, to, 0))
		k.Jump(0)
		k.Set(1)
	})

	ui.Watch(k.Get, func(v, _ float32) {
		if !animating {
			return
		}
		if v >= 1-1e-4 {
			shown = to
			animating = false
			if pairDirty {
				pairDirty = false
				latest := selected.Peek()
				applyPair(latest)
				applied = latest
			}
			c.SetTheme(nil)
			return
		}
		c.SetTheme(mixTheme(from, to, v))
	})

	ui.Effect(func() {
		p := c.Preferences()
		customAccent := selectedAccent.Get()
		selectedFamily := selectedFont.Get()
		selectedSize := selectedFontSize.Get()
		sel := selected.Get()
		if !prefsReady || p != prefs || customAccent != accent || selectedFamily != font || selectedSize != fontSize {
			prefs = p
			accent = customAccent
			font = selectedFamily
			fontSize = selectedSize
			prefsReady = true
			if customAccent.IsSet() {
				p.Accent = customAccent
			}
			palettes = make(map[string]*ui.Theme, len(registry))
			for _, def := range registry {
				palette := def.Theme().WithPreferences(p)
				palette.Font = font
				if fontSize > 0 && fontSize != DefaultFontSize {
					palette.FontSize *= fontSize / DefaultFontSize
				}
				palettes[def.ID] = palette
			}
		}
		if animating {
			pairDirty = true
			return
		}
		pairDirty = false
		applyPair(sel)
		if !ready {
			ready = true
			applied = sel
			shown = ui.Untrack(func() *ui.Theme { return c.Theme() })
			return
		}
		if sel != applied {
			applied = sel
			return
		}
		shown = ui.Untrack(func() *ui.Theme { return c.Theme() })
	})
}

func mixTheme(a, b *ui.Theme, k float32) *ui.Theme {
	out := *b
	if a == nil || b == nil {
		return &out
	}
	out.Dark = a.Dark
	if k >= 0.5 {
		out.Dark = b.Dark
	}
	mix := func(x, y style.Color) style.Color {
		if !x.IsSet() || !y.IsSet() {
			return y
		}
		if k <= 0 {
			return a.Resolve(x)
		}
		if k >= 1 {
			return b.Resolve(y)
		}
		return a.Resolve(x).Mix(b.Resolve(y), k)
	}
	out.Background = mix(a.Background, b.Background)
	out.Surface = mix(a.Surface, b.Surface)
	out.SurfaceHover = mix(a.SurfaceHover, b.SurfaceHover)
	out.SurfacePressed = mix(a.SurfacePressed, b.SurfacePressed)
	out.Border = mix(a.Border, b.Border)
	out.Text = mix(a.Text, b.Text)
	out.TextMuted = mix(a.TextMuted, b.TextMuted)
	out.Accent = mix(a.Accent, b.Accent)
	out.AccentHover = mix(a.AccentHover, b.AccentHover)
	out.AccentPressed = mix(a.AccentPressed, b.AccentPressed)
	out.AccentText = mix(a.AccentText, b.AccentText)
	out.InactiveAccent = mix(a.InactiveAccent, b.InactiveAccent)
	out.Danger = mix(a.Danger, b.Danger)
	out.Warning = mix(a.Warning, b.Warning)
	out.Success = mix(a.Success, b.Success)
	out.Selection = mix(a.Selection, b.Selection)
	out.Focus = mix(a.Focus, b.Focus)
	out.Scrollbar = mix(a.Scrollbar, b.Scrollbar)
	out.BorderStrong = mix(a.BorderStrong, b.BorderStrong)
	out.Inverse = mix(a.Inverse, b.Inverse)
	out.InverseText = mix(a.InverseText, b.InverseText)
	return &out
}
