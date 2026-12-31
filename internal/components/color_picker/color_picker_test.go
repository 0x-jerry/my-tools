package colorpicker

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

func waitPickerUI(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for range 1000 {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestPickerSyncsValueWithColorWell(t *testing.T) {
	value := ui.NewSignal("#22c55e")
	view := func() {
		ui.Themed(theme.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			Picker(Props{Value: value, Label: "高亮颜色"})
		})
	}
	tt := ui.NewTester(view, 360, 460)
	waitPickerUI(t, tt, "initial well", func() bool {
		info, ok := tt.AccessByRole(ui.RoleColorWell, "高亮颜色")
		return ok && info.Value == "#22c55e"
	})
	if err := tt.Click("高亮颜色"); err != nil {
		t.Fatal(err)
	}
	var hexName string
	waitPickerUI(t, tt, "picker hex field", func() bool {
		for _, info := range tt.AccessAll() {
			if info.Role == ui.RoleTextField {
				hexName = info.Name
				return true
			}
		}
		return false
	})
	if err := tt.Click(hexName); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("#ef4444")
	waitPickerUI(t, tt, "typed color", func() bool { return value.Get() == "#ef4444" })

	value.Set("#3b82f6")
	waitPickerUI(t, tt, "external color", func() bool {
		info, ok := tt.AccessByRole(ui.RoleColorWell, "高亮颜色")
		return ok && info.Value == "#3b82f6"
	})
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("#3b82f6") {
		t.Fatalf("hex text should not be visible: %v", tt.Texts())
	}
}
