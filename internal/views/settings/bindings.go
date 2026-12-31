package settings

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
)

type preferenceSignals struct {
	theme     *ui.Signal[string]
	light     *ui.Signal[string]
	dark      *ui.Signal[string]
	accent    *ui.Signal[string]
	font      *ui.Signal[string]
	fontSize  *ui.Signal[string]
	language  *ui.Signal[string]
	frequency *ui.Signal[string]
}

func newPreferenceSignals(ctrl *appsettings.Controller) preferenceSignals {
	return preferenceSignals{
		theme:     ui.NewSignal(string(ctrl.Theme())),
		light:     ui.NewSignal(string(ctrl.LightTheme())),
		dark:      ui.NewSignal(string(ctrl.DarkTheme())),
		accent:    ui.NewSignal(string(ctrl.Accent())),
		font:      ui.NewSignal(ctrl.Font()),
		fontSize:  ui.NewSignal(strconv.Itoa(ctrl.FontSize())),
		language:  ui.NewSignal(string(ctrl.Language())),
		frequency: ui.NewSignal(string(ctrl.UpdateFrequency())),
	}
}

func (p preferenceSignals) sync(ctrl *appsettings.Controller, tools []ToolToggle) {
	prefs := ctrl.Preferences()
	components.SetSignal(p.theme, string(prefs.Theme))
	components.SetSignal(p.light, string(prefs.LightTheme))
	components.SetSignal(p.dark, string(prefs.DarkTheme))
	components.SetSignal(p.accent, string(prefs.Accent))
	components.SetSignal(p.font, prefs.Font)
	components.SetSignal(p.fontSize, strconv.Itoa(prefs.FontSize))
	components.SetSignal(p.frequency, string(prefs.UpdateFrequency))
	components.SetSignal(p.language, string(prefs.Language))
	components.SelectLanguage(string(prefs.Language))
	for _, tool := range tools {
		if enabled := !ctrl.ToolDisabled(tool.ID); enabled != tool.Enabled.Peek() {
			tool.Enabled.Set(enabled)
		}
	}
}

func (p preferenceSignals) bind(ctrl *appsettings.Controller) {
	bindPreference(p.theme, func() string { return string(ctrl.Theme()) }, func(value string) error {
		return ctrl.SetTheme(appsettings.Theme(value))
	})
	bindPreference(p.light, func() string { return string(ctrl.LightTheme()) }, func(value string) error {
		return ctrl.SetLightTheme(appsettings.LightTheme(value))
	})
	bindPreference(p.dark, func() string { return string(ctrl.DarkTheme()) }, func(value string) error {
		return ctrl.SetDarkTheme(appsettings.DarkTheme(value))
	})
	bindPreference(p.accent, func() string { return string(ctrl.Accent()) }, func(value string) error {
		return ctrl.SetAccent(appsettings.AccentColor(value))
	})
	bindPreference(p.font, ctrl.Font, ctrl.SetFont)
	bindPreference(p.frequency, func() string { return string(ctrl.UpdateFrequency()) }, func(value string) error {
		return ctrl.SetUpdateFrequency(appsettings.UpdateFrequency(value))
	})
	bindPreference(p.language, func() string { return string(ctrl.Language()) }, func(value string) error {
		return ctrl.SetLanguage(appsettings.Language(value))
	})
	ui.Watch(p.fontSize.Get, func(value, _ string) {
		size, err := strconv.Atoi(value)
		if err != nil || ctrl.FontSize() == size {
			return
		}
		if err := ctrl.SetFontSize(size); err != nil {
			p.fontSize.Set(strconv.Itoa(ctrl.FontSize()))
		}
	})
}

func bindPreference[T comparable](signal *ui.Signal[T], get func() T, set func(T) error) {
	ui.Watch(signal.Get, func(value, _ T) {
		if get() == value {
			return
		}
		if err := set(value); err != nil {
			signal.Set(get())
		}
	})
}
