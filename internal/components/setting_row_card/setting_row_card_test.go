package settingrowcard

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

func TestSettingRowCardRendersSlots(t *testing.T) {
	view := func() {
		ui.Themed(theme.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			SettingRowCard(SettingRowCardProps{
				Title:       "标题",
				Description: "说明",
				Suffix: func() {
					ui.Text("后缀")
				},
				Children: func() {
					ui.Text("子内容")
				},
			})
		})
	}
	tt := ui.NewTester(view, 600, 300)
	for _, want := range []string{"标题", "说明", "后缀", "子内容"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q; texts=%v", want, tt.Texts())
		}
	}
}
