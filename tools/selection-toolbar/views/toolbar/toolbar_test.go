package toolbar

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/icons"
	"my-tools/internal/components/theme"
)

func TestToolbarViewItemsClickAndError(t *testing.T) {
	clicked := ""
	view := func() {
		ui.Themed(theme.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			Surface(func() {
				Panel(func() {
					Item(ItemProps{
						Label:    "翻译",
						Glyph:    "翻",
						Selected: true,
						OnClick:  func() { clicked = "translate" },
					})
					Divider()
					Item(ItemProps{
						Label:   "查词",
						Name:    "测试动作",
						Icon:    icons.Book,
						OnClick: func() { clicked = "lookup" },
					})
				})
				ErrorBar("无法打开链接")
			})
		})
	}
	tt := ui.NewTester(view, 420, 160)
	if !tt.HasText("翻译") || !tt.HasText("翻") || !tt.HasText("查词") || !tt.HasText("无法打开链接") {
		t.Fatalf("toolbar texts missing: %v", tt.Texts())
	}
	if err := tt.Hover("查词"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(600 * time.Millisecond)
	found := false
	for _, text := range tt.Texts() {
		if strings.Contains(text, "测试动作") {
			found = true
		}
	}
	if !found {
		t.Fatalf("tooltip missing name: %q", tt.Texts())
	}
	if err := tt.Click("查词"); err != nil {
		t.Fatal(err)
	}
	if clicked != "lookup" {
		t.Fatalf("clicked = %q", clicked)
	}
}
