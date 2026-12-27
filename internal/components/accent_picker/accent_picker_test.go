package accentpicker

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

func waitPickerUI(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for i := 0; i < 1000; i++ {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestAccentPickerSelectsPresetAndCustom(t *testing.T) {
	value := ui.NewSignal("")
	view := func() {
		ui.Themed(theme.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			Picker(Props{Value: value, Label: "主题色选择"})
			ui.Spacer().Style(style.Height(260))
		})
	}
	tt := ui.NewTester(view, 420, 360)
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, "主题色选择"); !ok {
		t.Fatal("accent group not found")
	}
	for _, name := range []string{"蓝色", "绿色", "红色", "黄色", "紫色", "自定义主题色"} {
		if _, ok := tt.AccessByRole(ui.RoleRadio, name); !ok {
			t.Fatalf("accent option %q not found", name)
		}
	}
	if err := tt.Click("蓝色"); err != nil {
		t.Fatal(err)
	}
	waitPickerUI(t, tt, "blue accent", func() bool { return value.Get() == "#4DABF7" })
	if info, ok := tt.AccessByRole(ui.RoleRadio, "蓝色"); !ok || !info.Checked {
		t.Fatalf("blue not checked: %+v", info)
	}

	value.Set("#123456")
	waitPickerUI(t, tt, "custom accent", func() bool {
		info, ok := tt.AccessByRole(ui.RoleRadio, "自定义主题色")
		return ok && info.Checked
	})
	if err := tt.Click("自定义主题色"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if err := tt.Click("绿色"); err != nil {
		t.Fatal(err)
	}
	waitPickerUI(t, tt, "green accent", func() bool { return value.Get() == "#69DB7C" })
	if info, ok := tt.AccessByRole(ui.RoleRadio, "绿色"); !ok || !info.Checked {
		t.Fatalf("green not checked: %+v", info)
	}
}
