package vocab

import (
	"context"
	"database/sql"
	"net/url"
	"testing"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/database"
	"my-tools/internal/tool"
	"my-tools/tools/vocab/controller"
	"my-tools/tools/vocab/dictionary"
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
func (h *testHost) Activate()                         {}
func (h *testHost) CloseTray()                        {}
func (h *testHost) Audio() tool.AudioPlayer           { return nil }
func (h *testHost) OpenLink(string) bool              { return false }
func (h *testHost) OpenExternal(string) error         { return nil }
func (h *testHost) ActionCatalog() tool.ActionCatalog { return nil }
func (h *testHost) Settings() *appsettings.Controller { return nil }
func (h *testHost) OpenSettings(string)               {}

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
	if err := database.Migrate(context.Background(), db, "vocab"); err != nil {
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
	if def.DeepLink == nil {
		t.Fatal("deep link handler missing")
	}
	u, err := url.Parse(VocabAddURL("apple"))
	if err != nil {
		t.Fatal(err)
	}
	def.DeepLink(tool.LinkRequest{Query: u.Query()}, host)
	if host.openID != "vocab" || host.openApply == nil {
		t.Fatalf("open = %q apply=%v", host.openID, host.openApply != nil)
	}
	host.openApply(ctrl)
	if ctrl.State().Term != "apple" {
		t.Fatalf("term = %q", ctrl.State().Term)
	}
}

func TestToolbarAddActionOpensDraftWithSelection(t *testing.T) {
	ctrl := newTestController(t)
	def := Tool()
	actions := def.ToolbarActions(nil)
	if len(actions) != 1 || actions[0].ID != "add" {
		t.Fatalf("actions = %+v", actions)
	}
	action := actions[0]
	host := &testHost{}
	if err := action.Run(tool.ActionRequest{Selection: " a&b "}, host); err != nil {
		t.Fatal(err)
	}
	if host.openID != "vocab" || host.openApply == nil {
		t.Fatalf("open = %q apply=%v", host.openID, host.openApply != nil)
	}
	host.openApply(ctrl)
	if ctrl.State().Term != "a&b" {
		t.Fatalf("term = %q", ctrl.State().Term)
	}

	host = &testHost{}
	if err := action.Run(tool.ActionRequest{Selection: "   "}, host); err != nil {
		t.Fatal(err)
	}
	if host.openID != "" {
		t.Fatal("empty selection opened tool")
	}
}
