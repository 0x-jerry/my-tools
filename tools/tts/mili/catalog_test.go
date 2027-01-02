package mili

import "testing"

func TestDefaultCatalogIsValid(t *testing.T) {
	cat := DefaultCatalog()
	if err := cat.Validate(); err != nil {
		t.Fatal(err)
	}
	if cat.TotalBytes() <= cat.Wasm.Size+cat.Yomi.Size+cat.Trunk.Size {
		t.Fatal("voice adapters not counted in total size")
	}
	for _, id := range []string{"suqing", "linxi", "luchuan"} {
		if _, ok := cat.Voice(id); !ok {
			t.Fatalf("missing %s voice", id)
		}
	}
	cat.Voices[0].Film.SHA256 = "bad"
	if err := cat.Validate(); err == nil {
		t.Fatal("invalid film checksum accepted")
	}
}
