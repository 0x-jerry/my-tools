package tools

import (
	"testing"

	"my-tools/internal/tool"
)

func TestAllIncludesBuiltInTools(t *testing.T) {
	reg, err := tool.NewRegistry(All()...)
	if err != nil {
		t.Fatal(err)
	}
	vocabDef, ok := reg.Lookup("vocab")
	if !ok || vocabDef.Name() != "生词本" || vocabDef.Summary() == "" {
		t.Fatalf("vocab tool missing: %+v", vocabDef)
	}
	if vocabDef.ContentView == nil || vocabDef.SettingView == nil || vocabDef.TrayView == nil || vocabDef.Settings == nil {
		t.Fatal("vocab tool views or settings model missing")
	}
	if vocabDef.Icon != "notebook-pen" || vocabDef.DeepLink == nil {
		t.Fatalf("vocab icon or deep link missing: icon=%q", vocabDef.Icon)
	}
	sel, ok := reg.Lookup("selection-toolbar")
	if !ok || sel.Name() == "" || sel.Summary() == "" {
		t.Fatalf("selection-toolbar missing: %+v", sel)
	}
	if sel.ContentView == nil || sel.SettingView == nil || sel.TrayView == nil || sel.Settings == nil || sel.Activate == nil || sel.Open == nil {
		t.Fatal("selection-toolbar wiring missing")
	}
	if sel.DeepLink != nil || sel.NativeLink != nil {
		t.Fatal("selection-toolbar must not handle deep links")
	}
}

func TestAllIncludesInputVisualizer(t *testing.T) {
	reg, err := tool.NewRegistry(All()...)
	if err != nil {
		t.Fatal(err)
	}
	def, ok := reg.Lookup("input-visualizer")
	if !ok || def.Name() == "" || def.Summary() == "" {
		t.Fatalf("input-visualizer missing: %+v", def)
	}
	if def.Icon != "keyboard" || def.Settings == nil || def.ContentView == nil || def.SettingView != nil || def.Activate == nil || def.Open == nil {
		t.Fatalf("input-visualizer wiring missing: %+v", def)
	}
	if def.DeepLink != nil || def.TrayView != nil || def.ToolbarActions != nil {
		t.Fatal("input-visualizer should not have deep links, tray or toolbar actions")
	}
}

func TestAllIncludesTranslate(t *testing.T) {
	reg, err := tool.NewRegistry(All()...)
	if err != nil {
		t.Fatal(err)
	}
	def, ok := reg.Lookup("translate")
	if !ok || def.Name() == "" || def.Summary() == "" {
		t.Fatalf("translate missing: %+v", def)
	}
	if def.Icon != "languages" || def.Settings == nil || def.ContentView == nil || def.Open == nil {
		t.Fatalf("translate wiring missing: %+v", def)
	}
	if def.Activate != nil || def.SettingView != nil || def.TrayView != nil || def.DeepLink != nil || def.ToolbarActions != nil {
		t.Fatal("translate should not have background, settings, tray, deep-link or toolbar wiring")
	}
}
