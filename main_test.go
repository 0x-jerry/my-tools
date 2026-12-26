package main

import (
	"net/http"
	"testing"
)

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

	client := &http.Client{}
	t.Cleanup(client.CloseIdleConnections)
	dictReg, err := newDictionaryRegistry(client)
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, a := range dictReg.All() {
		ids = append(ids, a.ID())
	}
	want := []string{"freedict-en", "wiktionary-zh", "qianp-zh"}
	if len(ids) != len(want) {
		t.Fatalf("adapters = %v", ids)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("adapters = %v, want %v", ids, want)
		}
	}
}
