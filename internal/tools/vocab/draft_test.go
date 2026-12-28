package vocab

import (
	"context"
	"database/sql"
	"testing"

	"my-tools/internal/data"
	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab/controller"
	"my-tools/internal/tools/vocab/dictionary"
)

type testHost struct {
	confirmed bool
	confirm   int
	openID    string
	openApply func(tool.Controller)
}

func (h *testHost) Confirm(_ tool.ConfirmRequest, fn func()) {
	h.confirm++
	if h.confirmed && fn != nil {
		fn()
	}
}
func (h *testHost) OpenTool(id string, apply func(tool.Controller)) {
	h.openID = id
	h.openApply = apply
}
func (h *testHost) Activate()               {}
func (h *testHost) CloseTray()              {}
func (h *testHost) Audio() tool.AudioPlayer { return nil }

func newTestController(t *testing.T) *controller.Controller {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}
	if err := data.Migrate(context.Background(), db, "vocab"); err != nil {
		t.Fatal(err)
	}
	reg, err := dictionary.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	ctrl, err := controller.NewController(context.Background(), controller.NewStore(db), reg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ctrl.Close() })
	ctrl.SetDebounce(0)
	return ctrl
}

func TestOpenDraftConfirmsBeforeReplacingDirtyDraft(t *testing.T) {
	ctrl := newTestController(t)
	host := &testHost{}
	OpenDraft(ctrl, "apple", host)
	if ctrl.State().Term != "apple" {
		t.Fatalf("term = %q", ctrl.State().Term)
	}
	OpenDraft(ctrl, "banana", host)
	if host.confirm != 1 || ctrl.State().Term != "apple" {
		t.Fatalf("confirm=%d term=%q", host.confirm, ctrl.State().Term)
	}
	host.confirmed = true
	OpenDraft(ctrl, "banana", host)
	if host.confirm != 2 || ctrl.State().Term != "banana" {
		t.Fatalf("confirm=%d term=%q", host.confirm, ctrl.State().Term)
	}
}

func TestVocabLinkHandlerOpensOwnDraft(t *testing.T) {
	ctrl := newTestController(t)
	host := &testHost{}
	def := Tool()
	if len(def.Links) != 1 {
		t.Fatalf("links = %d", len(def.Links))
	}
	raw := VocabAddURL("apple")
	if !def.Links[0].Match(raw) {
		t.Fatal("link did not match")
	}
	def.Links[0].Handle(raw, host)
	if host.openID != "vocab" || host.openApply == nil {
		t.Fatalf("open = %q apply=%v", host.openID, host.openApply != nil)
	}
	host.openApply(ctrl)
	if ctrl.State().Term != "apple" {
		t.Fatalf("term = %q", ctrl.State().Term)
	}
}
