package selectcustom

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

func TestCustomSelectChooseAndOpenUpward(t *testing.T) {
	value := ui.NewSignal("a")
	options := []SelectOption{
		{Value: "a", Label: "来源 A"},
		{Value: "b", Label: "来源 B"},
	}
	view := func() {
		ui.Themed(theme.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(240, 20, 20, 20))).Children(func() {
				CustomSelect(CustomSelectProps{
					Value:   value,
					Options: options,
					Label:   "选择来源",
					Top:     true,
				})
			})
		})
	}
	tt := ui.NewTester(view, 480, 520)

	if err := tt.Click("选择来源"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100 && !tt.HasText("来源 B"); i++ {
		tt.Frame()
	}
	if !tt.HasText("来源 B") {
		t.Fatalf("options missing: %v", tt.Texts())
	}
	trigger, ok := tt.Find("选择来源")
	if !ok {
		t.Fatal("trigger not found")
	}
	option, ok := tt.Find("来源 B")
	if !ok {
		t.Fatal("option not found")
	}
	if option.Y >= trigger.Y {
		t.Fatalf("expected top placement: option Y=%v trigger Y=%v", option.Y, trigger.Y)
	}
	if err := tt.Click("来源 B"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100 && value.Get() != "b"; i++ {
		tt.Frame()
	}
	if value.Get() != "b" {
		t.Fatalf("value = %q", value.Get())
	}
	if !tt.HasText("来源 B") {
		t.Fatalf("trigger did not update: %v", tt.Texts())
	}
}
