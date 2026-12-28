package input

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

// ShortcutRecorderProps describes a shortcut field bound to a key shortcut.
type ShortcutRecorderProps struct {
	Value       *ui.Signal[ui.KeyShortcut]
	Label       string
	Placeholder string
	Disabled    func() bool
	OnChange    func()
}

// ShortcutRecorder renders a themed shortcut recorder field.
func ShortcutRecorder(p ShortcutRecorderProps) ui.Element {
	rec := ui.ShortcutRecorder(p.Value).Label(p.Label)
	if p.Placeholder != "" {
		rec = rec.Placeholder(p.Placeholder)
	}
	out := rec.Style(style.Of(
		style.Width(style.MaxContent),
		style.MinWidth(180),
		style.Height(theme.ControlHeight),
		style.Align(style.Stretch),
	))
	if p.Disabled != nil {
		out = out.Disabled(p.Disabled)
	}
	if p.OnChange != nil {
		out = out.OnChange(p.OnChange)
	}
	return out
}
