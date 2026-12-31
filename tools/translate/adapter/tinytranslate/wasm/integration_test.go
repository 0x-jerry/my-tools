package wasm

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestWasmIntegration(t *testing.T) {
	dir := os.Getenv("TRANSLATE_TEST_DIR")
	if dir == "" {
		t.Skip("set TRANSLATE_TEST_DIR to a directory with tinytranslate.wasm and the five unpacked .ttpack files")
	}
	path := func(name string) string { return dir + string(os.PathSeparator) + name }
	if _, err := os.Stat(path("tinytranslate.wasm")); err != nil {
		t.Skip("missing test wasm")
	}
	e := New(path("tinytranslate.wasm"), path("core.ttpack"), path("en.ttpack"), path("en_in.ttpack"), path("zh.ttpack"), path("zh_out.ttpack"))
	got, err := e.Translate(context.Background(), "Hello, how are you?")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("translation: %q", got)
	if strings.TrimSpace(got) == "" {
		t.Fatal("empty translation")
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Translate(context.Background(), "again"); err == nil {
		t.Fatal("closed engine accepted a translation")
	}
}
