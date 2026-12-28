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
