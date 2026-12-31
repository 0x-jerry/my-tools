package components

import (
	"github.com/egoist/mygo/ui"

	accent_picker "my-tools/internal/components/accent_picker"
	color_picker "my-tools/internal/components/color_picker"
	"my-tools/internal/components/language"
	"my-tools/internal/components/theme"
	theme_picker "my-tools/internal/components/theme_picker"
	"my-tools/locales"
)

func LightTheme() *ui.Theme { return theme.LightTheme() }
func DarkTheme() *ui.Theme  { return theme.DarkTheme() }
func BeigeTheme() *ui.Theme { return theme.BeigeTheme() }
func Install(c *ui.Context) { theme.Install(c) }

type ThemeDefinition = theme.ThemeDef

const (
	ThemeIDLight = theme.IDLight
	ThemeIDBeige = theme.IDBeige
	ThemeIDDark  = theme.IDDark
)

func Themes() []ThemeDefinition { return theme.All() }

func ThemeByID(id string) (ThemeDefinition, bool) { return theme.ByID(id) }

func SelectThemes(lightID, darkID string) { theme.Select(lightID, darkID) }
func SelectAccent(hex string)             { theme.SelectAccentHex(hex) }
func SelectFont(family string)            { theme.SelectFont(family) }
func SelectFontSize(size float32)         { theme.SelectFontSize(size) }

func Messages() locales.Messages { return language.M() }
func CurrentLocale() string      { return language.CurrentLocale() }
func SelectLanguage(tag string) {
	if tag == "system" {
		tag = ""
	}
	language.Set(tag)
}
func SelectedLanguage() string { return language.Selected() }

type ThemeOption = theme_picker.Option
type ThemePickerProps = theme_picker.Props

func ThemePicker(p ThemePickerProps) ui.Element { return theme_picker.Picker(p) }

type AccentPickerProps = accent_picker.Props

func AccentPicker(p AccentPickerProps) ui.Element { return accent_picker.Picker(p) }

type ColorPickerProps = color_picker.Props

func ColorPicker(p ColorPickerProps) ui.Element { return color_picker.Picker(p) }
