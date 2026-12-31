package llm

import (
	"context"
	"database/sql"
	"net/url"
	"strings"
	"testing"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
	"my-tools/tools/llm/controller"
)

type testHost struct {
	target tool.Controller
	links  []string
}

func (h *testHost) Confirm(tool.ConfirmRequest, func()) {}
func (h *testHost) OpenTool(id string, apply func(tool.Controller)) {
	if id == controller.ToolID && h.target != nil && apply != nil {
		apply(h.target)
	}
}
func (h *testHost) Activate()               {}
func (h *testHost) CloseTray()              {}
func (h *testHost) Audio() tool.AudioPlayer { return nil }
func (h *testHost) OpenLink(raw string) bool {
	h.links = append(h.links, raw)
	return true
}
func (h *testHost) OpenExternal(string) error         { return nil }
func (h *testHost) ActionCatalog() tool.ActionCatalog { return nil }
func (h *testHost) Settings() *appsettings.Controller { return nil }
func (h *testHost) OpenSettings(string)               {}

func openToolController(t *testing.T, def tool.Definition) (*controller.Controller, *sql.DB) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	ctl, err := def.Open(tool.Env{Ctx: ctx, DB: func(context.Context) (*sql.DB, error) { return db, nil }})
	if err != nil {
		t.Fatal(err)
	}
	c, ok := ctl.(*controller.Controller)
	if !ok {
		t.Fatal("unexpected controller")
	}
	t.Cleanup(func() { _ = c.Close() })
	return c, db
}

func TestToolDefinitionAndDynamicActions(t *testing.T) {
	def := Tool()
	if def.ID != "llm" || def.Icon != "message-square-more" || def.Name() == "" || def.Summary() == "" || len(def.Tags()) == 0 {
		t.Fatalf("definition = %+v", def)
	}
	ctrl, _ := openToolController(t, def)
	actions := def.ToolbarActions(ctrl)
	if len(actions) != 1 || actions[0].ID != "agent-explain" || actions[0].Name() != "Explain" || actions[0].Description() == "" {
		t.Fatalf("actions = %+v", actions)
	}
	host := &testHost{}
	if err := actions[0].Run(tool.ActionRequest{Selection: "hello & 世界"}, host); err != nil {
		t.Fatal(err)
	}
	if len(host.links) != 1 {
		t.Fatalf("links = %v", host.links)
	}
	u, err := url.Parse(host.links[0])
	if err != nil || u.Scheme != "mytools" || u.Query().Get("agent") != "explain" || u.Query().Get("text") != "hello & 世界" {
		t.Fatalf("link = %s err=%v", host.links[0], err)
	}
}

func TestDeepLinkRejectsBadAgentAndOpensValidChat(t *testing.T) {
	def := Tool()
	ctrl, _ := openToolController(t, def)
	host := &testHost{target: ctrl}
	def.DeepLink(tool.LinkRequest{Query: url.Values{}}, host)
	if snap := ctrl.Snapshot(); snap.Nav.Page != controller.PagePrompts || snap.Nav.Notice.Kind != "missing-agent" || len(snap.Chats) != 0 {
		t.Fatalf("missing agent snapshot = %+v", snap)
	}
	def.DeepLink(tool.LinkRequest{Query: url.Values{"agent": {"bad agent"}}}, host)
	if snap := ctrl.Snapshot(); snap.Nav.Notice.Kind != "invalid-agent" || len(snap.Chats) != 0 {
		t.Fatalf("invalid agent snapshot = %+v", snap)
	}
	def.DeepLink(tool.LinkRequest{Query: url.Values{"agent": {"explain"}, "text": {"hello"}}}, host)
	snap := ctrl.Snapshot()
	if len(snap.Chats) != 1 || snap.Composer != "hello" || snap.Notice.Kind != "key" || !strings.Contains(snap.Chat.Title, "Explain") {
		t.Fatalf("valid deep link snapshot = %+v", snap)
	}
}
