package selectbox

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

func TestSelectChooseAndOpenUpward(t *testing.T) {
	value := ui.NewSignal("a")
	options := []SelectOption{
		{Value: "a", Label: "来源 A"},
		{Value: "b", Label: "来源 B"},
	}
	view := func() {
		ui.Themed(theme.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(240, 20, 20, 20))).Children(func() {
				Select(SelectProps{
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

func TestSelectEmptyPlaceholderAndHint(t *testing.T) {
	value := ui.NewSignal("")
	view := func() {
		ui.Themed(theme.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(80, 20, 20, 20))).Children(func() {
				Select(SelectProps{
					Value:       value,
					Label:       "选择来源",
					Placeholder: "未启用词典",
					EmptyText:   "请先在设置中启用词典",
				})
			})
		})
	}
	tt := ui.NewTester(view, 480, 300)
	if !tt.HasText("未启用词典") {
		t.Fatalf("placeholder missing: %v", tt.Texts())
	}
	if tt.HasText("请先在设置中启用词典") {
		t.Fatalf("empty hint visible before open: %v", tt.Texts())
	}
	if err := tt.Click("选择来源"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100 && !tt.HasText("请先在设置中启用词典"); i++ {
		tt.Frame()
	}
	if !tt.HasText("请先在设置中启用词典") {
		t.Fatalf("empty hint missing: %v", tt.Texts())
	}
}

func TestSelectFillWidthStretchesToContainer(t *testing.T) {
	value := ui.NewSignal("a")
	options := []SelectOption{{Value: "a", Label: "短"}}
	view := func() {
		ui.Themed(theme.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20))).Children(func() {
				ui.Box().Style(style.Of(style.Width(300))).Children(func() {
					Select(SelectProps{Value: value, Label: "填充选择", FillWidth: true, Options: options})
				})
				Select(SelectProps{Value: value, Label: "自动选择", Options: options})
			})
		})
	}
	tt := ui.NewTester(view, 480, 300)
	fill, ok := tt.Find("填充选择")
	if !ok {
		t.Fatal("fill select not found")
	}
	auto, ok := tt.Find("自动选择")
	if !ok {
		t.Fatal("auto select not found")
	}
	if fill.W < 280 || auto.W >= 200 {
		t.Fatalf("widths fill=%v auto=%v", fill.W, auto.W)
	}
}

func TestSelectAutoWidthFollowsSelectedLabel(t *testing.T) {
	value := ui.NewSignal("a")
	view := func() {
		ui.Themed(theme.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(80, 20, 20, 20))).Children(func() {
				Select(SelectProps{
					Value: value,
					Label: "选择来源",
					Options: []SelectOption{
						{Value: "a", Label: "短"},
						{Value: "b", Label: "很长的选项文字"},
					},
				})
			})
		})
	}
	tt := ui.NewTester(view, 480, 300)
	before, ok := tt.Find("选择来源")
	if !ok {
		t.Fatal("trigger not found")
	}
	if err := tt.Click("选择来源"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100 && !tt.HasText("很长的选项文字"); i++ {
		tt.Frame()
	}
	if err := tt.Click("很长的选项文字"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100 && value.Get() != "b"; i++ {
		tt.Frame()
	}
	for range 100 {
		tt.Frame()
		after, ok := tt.Find("选择来源")
		if ok && after.W > before.W {
			return
		}
	}
	t.Fatalf("auto width did not grow: before=%+v texts=%v", before, tt.Texts())
}
