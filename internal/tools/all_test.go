package tools

import (
	"testing"

	"my-tools/internal/tool"
)

func TestAllIncludesVocab(t *testing.T) {
	reg, err := tool.NewRegistry(All()...)
	if err != nil {
		t.Fatal(err)
	}
	defs := reg.List()
	if len(defs) != 1 || defs[0].ID != "vocab" || defs[0].Name() != "生词本" || defs[0].Summary() == "" {
		t.Fatalf("tools = %+v", defs)
	}
	if defs[0].ContentView == nil || defs[0].SettingView == nil || defs[0].Settings == nil {
		t.Fatal("vocab tool views or settings model missing")
	}
	if _, ok := reg.Lookup("vocab"); !ok {
		t.Fatal("vocab tool missing")
	}
}
