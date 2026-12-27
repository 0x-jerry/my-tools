package themepicker

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

func TestPickerSelectsThemeAndMarksChoice(t *testing.T) {
	value := ui.NewSignal("light")
	view := func() {
		ui.Themed(theme.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			Picker(Props{
				Value: value,
				Label: "浅色主题选择",
				Options: []Option{
					{Value: "light", Label: "标准", Name: "浅色标准", Theme: theme.LightTheme()},
					{Value: "beige", Label: "米色", Name: "浅色米色", Theme: theme.BeigeTheme()},
				},
			})
		})
	}
	tt := ui.NewTester(view, 400, 200)
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, "浅色主题选择"); !ok {
		t.Fatal("theme group not found")
	}
	first, ok := tt.AccessByRole(ui.RoleRadio, "浅色标准")
	if !ok || !first.Checked {
		t.Fatalf("default theme not checked: %+v", first)
	}
	if err := tt.Click("浅色米色"); err != nil {
		t.Fatal(err)
	}
	if value.Get() != "beige" {
		t.Fatalf("value = %q", value.Get())
	}
	second, ok := tt.AccessByRole(ui.RoleRadio, "浅色米色")
	if !ok || !second.Checked {
		t.Fatalf("clicked theme not checked: %+v", second)
	}
	first, _ = tt.AccessByRole(ui.RoleRadio, "浅色标准")
	if first.Checked {
		t.Fatal("old theme stayed checked")
	}
}
