package content

import (
	"context"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/translate/adapter"
	"my-tools/tools/translate/adapter/tinytranslate"
	"my-tools/tools/translate/controller"
)

func TestPageShowsLanguageChoicesAndMissingModels(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	reg, err := adapter.NewRegistry(tinytranslate.NewFactory())
	if err != nil {
		t.Fatal(err)
	}
	ctrl, err := controller.New(context.Background(), nil, reg, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ctrl.Close()
	var opened []string
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			Page(ctrl, nil, func(text string) { opened = append(opened, text) })()
		})
	}
	tt := ui.NewTester(view, 1200, 1000)
	for range 20 {
		tt.Frame()
	}
	if !tt.HasText("翻译") || !tt.HasText("模型下载") || !tt.HasText("译文") || !tt.HasExactText("下载") {
		t.Fatalf("missing page texts: %v", tt.Texts())
	}
	if !tt.HasText("选择用于翻译的引擎") || !tt.HasText("TinyTranslate") || !tt.HasText("源语言") || !tt.HasText("目标语言") || !tt.HasText("English") || !tt.HasText("中文") {
		t.Fatalf("empty select values: %v", tt.Texts())
	}
	translateRect, ok := tt.Find("译文")
	if !ok {
		t.Fatal("missing translation card")
	}
	downloadRect, ok := tt.Find("模型下载")
	if !ok || downloadRect.Y <= translateRect.Y {
		t.Fatalf("download card y=%v translation card y=%v", downloadRect.Y, translateRect.Y)
	}
	if err := tt.Click("打开悬浮窗"); err != nil {
		t.Fatal(err)
	}
	if len(opened) != 1 || opened[0] != "" {
		t.Fatalf("opened = %v", opened)
	}
}
