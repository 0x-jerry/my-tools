package translate

import (
	"encoding/json"
	"net/url"
	"testing"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
)

type fakeRuntime struct {
	opened  []string
	stopped int
}

func (r *fakeRuntime) Open(text string) error {
	r.opened = append(r.opened, text)
	return nil
}
func (r *fakeRuntime) Stop() { r.stopped++ }

type fakeHost struct {
	opened []string
}

func (h *fakeHost) Confirm(tool.ConfirmRequest, func())         {}
func (h *fakeHost) OpenTool(id string, _ func(tool.Controller)) { h.opened = append(h.opened, id) }
func (h *fakeHost) Activate()                                   {}
func (h *fakeHost) CloseTray()                                  {}
func (h *fakeHost) Audio() tool.AudioPlayer                     { return nil }
func (h *fakeHost) OpenLink(string) bool                        { return false }
func (h *fakeHost) OpenExternal(string) error                   { return nil }
func (h *fakeHost) OpenSettings(string)                         {}
func (h *fakeHost) ActionCatalog() tool.ActionCatalog           { return nil }
func (h *fakeHost) Settings() *appsettings.Controller           { return nil }

func TestToolbarActionOpensFloatingWithoutMainPage(t *testing.T) {
	state := &runtimeState{}
	def := toolDefinition(state)
	actions := def.ToolbarActions(nil)
	if len(actions) != 1 || actions[0].ID != "translate-selection" || actions[0].Name() == "" || actions[0].Description() == "" {
		t.Fatalf("actions = %+v", actions)
	}
	host := &fakeHost{}
	if err := actions[0].Run(tool.ActionRequest{Selection: "  "}, host); err != nil {
		t.Fatal(err)
	}
	rt := &fakeRuntime{}
	state.set(rt)
	if err := actions[0].Run(tool.ActionRequest{Selection: "hello"}, host); err != nil {
		t.Fatal(err)
	}
	if len(rt.opened) != 1 || rt.opened[0] != "hello" || len(host.opened) != 0 {
		t.Fatalf("runtime=%v host=%v", rt.opened, host.opened)
	}
	rt.opened = nil
	state.clear(rt)
	if err := actions[0].Run(tool.ActionRequest{Selection: "x"}, host); err == nil {
		t.Fatal("missing runtime did not error")
	}
}

func TestNativeLinkAndDeepLinkOpenFloating(t *testing.T) {
	state := &runtimeState{}
	rt := &fakeRuntime{}
	state.set(rt)
	def := toolDefinition(state)
	host := &fakeHost{}
	raw, err := def.NativeLink(json.RawMessage(`{"action":"translate","text":" 中文\n第二行 "}`))
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "mytools" {
		t.Fatalf("url = %q, %v", raw, err)
	}
	def.DeepLink(tool.LinkRequest{Query: u.Query()}, host)
	if len(rt.opened) != 1 || rt.opened[0] != " 中文\n第二行 " {
		t.Fatalf("opened = %v", rt.opened)
	}
	if len(host.opened) != 0 {
		t.Fatal("deep link opened main page")
	}
	if _, err := def.NativeLink(json.RawMessage(`{"action":"other","text":"x"}`)); err == nil {
		t.Fatal("invalid native action accepted")
	}
	rt.opened = nil
	def.DeepLink(tool.LinkRequest{Query: url.Values{"action": {"other"}, "text": {"x"}}}, host)
	if len(rt.opened) != 0 {
		t.Fatal("invalid deep link opened runtime")
	}
}
