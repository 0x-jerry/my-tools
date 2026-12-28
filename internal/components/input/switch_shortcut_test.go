package input

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

func TestSwitchTogglesAndRunsOnChange(t *testing.T) {
	checked := ui.NewSignal(false)
	changes := 0
	view := func() {
		ui.Themed(theme.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.Of(style.Width(style.Fill), style.Padding(20))).Children(func() {
				Switch(SwitchProps{
					Checked: checked,
					Label:   "监听剪贴板",
					OnChange: func() {
						changes++
					},
				})
			})
		})
	}
	tt := ui.NewTester(view, 420, 120)
	if err := tt.Click("监听剪贴板"); err != nil {
		t.Fatal(err)
	}
	waitInputUI(t, tt, "switch on", func() bool { return checked.Get() })
	if changes != 1 {
		t.Fatalf("changes = %d", changes)
	}
	// Programmatic changes must not count as user edits.
	checked.Set(false)
	tt.Frame()
	if changes != 1 {
		t.Fatalf("programmatic change fired OnChange: %d", changes)
	}
}

func TestShortcutRecorderRecordsAndRunsOnChange(t *testing.T) {
	value := ui.NewSignal(ui.KeyShortcut{Mods: ui.Alt, Key: ui.KeySpace})
	changes := 0
	view := func() {
		ui.Themed(theme.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.Of(style.Width(style.Fill), style.Padding(20))).Children(func() {
				ShortcutRecorder(ShortcutRecorderProps{
					Value:    value,
					Label:    "全局快捷键",
					OnChange: func() { changes++ },
				})
			})
		})
	}
	tt := ui.NewTester(view, 420, 120)
	if err := tt.Click("全局快捷键"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyK)
	waitInputUI(t, tt, "shortcut recorded", func() bool {
		return value.Get() == (ui.KeyShortcut{Mods: ui.Ctrl | ui.Shift, Key: ui.KeyK})
	})
	if changes != 1 {
		t.Fatalf("changes = %d", changes)
	}
}
