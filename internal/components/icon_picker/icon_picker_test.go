package iconpicker

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

func triggerPixels(t *testing.T, tt *ui.Tester, label string) []byte {
	t.Helper()
	rect, ok := tt.Find(label)
	if !ok {
		t.Fatalf("trigger %q not found", label)
	}
	img := tt.Image()
	var out []byte
	for y := int(rect.Y); y < int(rect.Y+rect.H); y++ {
		off := img.PixOffset(int(rect.X), y)
		out = append(out, img.Pix[off:off+int(rect.W)*4]...)
	}
	return out
}

func TestPickerShowsSelectedIcon(t *testing.T) {
	value := ui.NewSignal("book")
	view := func() {
		ui.Themed(theme.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.Of(style.Padding(40))).Children(func() {
				Picker(Props{Value: value, Label: "选择图标"})
			})
		})
	}
	tt := ui.NewTester(view, 480, 520)
	before := triggerPixels(t, tt, "选择图标")

	if err := tt.Click("选择图标"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100 && !tt.HasText("pencil"); i++ {
		tt.Frame()
	}
	if err := tt.Click("pencil"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100 && value.Get() != "pencil"; i++ {
		tt.Frame()
	}
	for i := 0; i < 100 && tt.HasText("pencil"); i++ {
		tt.Frame()
	}
	tt.Frame()
	if value.Get() != "pencil" {
		t.Fatalf("value = %q", value.Get())
	}
	if after := triggerPixels(t, tt, "选择图标"); bytes.Equal(before, after) {
		t.Fatal("trigger icon did not change after selecting a new icon")
	}
}

func TestPickerSearchFiltersIcons(t *testing.T) {
	value := ui.NewSignal("book")
	view := func() {
		ui.Themed(theme.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.Of(style.Padding(40))).Children(func() {
				Picker(Props{Value: value, Label: "选择图标"})
			})
		})
	}
	tt := ui.NewTester(view, 480, 520)
	if err := tt.Click("选择图标"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100 && !tt.HasText("pencil"); i++ {
		tt.Frame()
	}
	if err := tt.Click("选择图标 搜索"); err != nil {
		t.Fatal(err)
	}
	tt.Type("scan-text")
	for i := 0; i < 100; i++ {
		tt.Frame()
		if tt.HasText("scan-text") && !tt.HasText("pencil") {
			break
		}
		if i == 99 {
			t.Fatalf("search did not filter icons: %v", tt.Texts())
		}
	}
	if err := tt.Click("scan-text"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100 && value.Get() != "scan-text"; i++ {
		tt.Frame()
	}
	if value.Get() != "scan-text" {
		t.Fatalf("value = %q", value.Get())
	}
}
