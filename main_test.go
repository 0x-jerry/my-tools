package main

import "testing"

func TestApplicationRegistries(t *testing.T) {
	toolsReg, err := newToolRegistry()
	if err != nil {
		t.Fatal(err)
	}
	defs := toolsReg.List()
	if len(defs) != 1 || defs[0].ID != "vocab" || defs[0].Name != "生词本" || defs[0].Summary == "" {
		t.Fatalf("tools = %+v", defs)
	}
	if _, ok := toolsReg.Lookup("vocab"); !ok {
		t.Fatal("vocab tool missing")
	}
}
