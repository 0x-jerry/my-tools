package input

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

func TestSecretInputToggleInsideField(t *testing.T) {
	value := ui.NewSignal("sk-secret")
	visible := ui.NewSignal(false)
	view := func() {
		ui.Themed(theme.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.Of(style.Width(style.Fill), style.Padding(20))).Children(func() {
				SecretInput(SecretInputProps{
					Value: value, Visible: visible, Label: "API Key", ToggleLabel: "切换 API Key 可见性", Placeholder: "请输入 API Key",
				})
			})
		})
	}
	tt := ui.NewTester(view, 480, 200)
	tt.Frame()
	field, ok1 := tt.Find("API Key")
	toggle, ok2 := tt.Find("切换 API Key 可见性")
	if !ok1 || !ok2 {
		t.Fatalf("field=%v toggle=%v", ok1, ok2)
	}
	if toggle.Y < field.Y || toggle.Y+toggle.H > field.Y+field.H {
		t.Fatalf("toggle should sit inside the field: field=%+v toggle=%+v", field, toggle)
	}
	if toggle.X < field.X || toggle.X+toggle.W > field.X+field.W+1 {
		t.Fatalf("toggle should be at the trailing edge: field=%+v toggle=%+v", field, toggle)
	}
	if err := tt.Click("切换 API Key 可见性"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !visible.Get() {
		t.Fatal("toggle should reveal the value")
	}
	if err := tt.Click("切换 API Key 可见性"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if visible.Get() {
		t.Fatal("toggle should hide the value again")
	}
}
