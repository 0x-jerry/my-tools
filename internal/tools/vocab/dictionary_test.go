package vocab

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"

	"my-tools/internal/data"
	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab/controller"
)

func TestDictionaryRegistryOrder(t *testing.T) {
	client := &http.Client{}
	t.Cleanup(client.CloseIdleConnections)
	reg, err := newDictionaryRegistry(client)
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, a := range reg.All() {
		ids = append(ids, a.ID())
	}
	want := []string{"cambridge-en-zh", "wiktionary-zh"}
	if len(ids) != len(want) {
		t.Fatalf("adapters = %v", ids)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("adapters = %v, want %v", ids, want)
		}
	}
}

func TestToolOpensWithDefaultDictionaryRegistry(t *testing.T) {
	db := data.NewDatabase(filepath.Join(t.TempDir(), "vocab.db"))
	t.Cleanup(func() { _ = db.Close() })
	ctrl, err := Tool().Open(tool.Env{Ctx: context.Background(), DB: db.Get})
	if err != nil {
		t.Fatal(err)
	}
	c, ok := ctrl.(*controller.Controller)
	if !ok {
		t.Fatalf("controller = %T", ctrl)
	}
	if got := len(c.State().Adapters); got != 2 {
		t.Fatalf("adapters = %d", got)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
}
