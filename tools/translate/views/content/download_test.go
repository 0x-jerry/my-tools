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

func TestDownloadResourcesGroupLanguageFiles(t *testing.T) {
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
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			Page(ctrl, nil, func(string) {})()
		})
	}
	tt := ui.NewTester(view, 1200, 1000)
	waitFor := func(cond func() bool) {
		t.Helper()
		for range 100 {
			tt.Frame()
			if cond() {
				return
			}
		}
		t.Fatalf("condition not met; texts=%v", tt.Texts())
	}
	waitFor(func() bool {
		return tt.HasText("TinyTranslate") && tt.HasText("core") &&
			tt.HasText("English 模型包") && tt.HasText("中文 模型包")
	})
	if tt.HasText("en.ttpack") || tt.HasText("zh.ttpack") {
		t.Fatalf("language files shown before expanding: %v", tt.Texts())
	}
	if err := tt.Click("English 模型包"); err != nil {
		t.Fatal(err)
	}
	waitFor(func() bool {
		return tt.HasText("en.ttpack") && tt.HasText("en_in.ttpack") && tt.HasText("en_out.ttpack")
	})
	if tt.HasText("zh.ttpack") {
		t.Fatalf("other language expanded: %v", tt.Texts())
	}
}
