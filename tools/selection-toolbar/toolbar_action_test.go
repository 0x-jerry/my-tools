package selectiontoolbar

import (
	"errors"
	"net/url"
	"testing"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
	"my-tools/tools/selection-toolbar/controller"
)

type actionHost struct {
	opened string
	err    error
}

func (h *actionHost) Confirm(tool.ConfirmRequest, func())    {}
func (h *actionHost) OpenTool(string, func(tool.Controller)) {}
func (h *actionHost) Activate()                              {}
func (h *actionHost) CloseTray()                             {}
func (h *actionHost) Audio() tool.AudioPlayer                { return nil }
func (h *actionHost) OpenLink(string) bool                   { return false }
func (h *actionHost) OpenExternal(raw string) error {
	h.opened = raw
	return h.err
}
func (h *actionHost) ActionCatalog() tool.ActionCatalog { return nil }
func (h *actionHost) Settings() *appsettings.Controller { return nil }
func (h *actionHost) OpenSettings(string)               {}

func TestDeepLinkActionExpandsTemplateAndReportsOpenFailure(t *testing.T) {
	def := Tool()
	var action tool.ToolbarAction
	for _, candidate := range def.ToolbarActions(nil) {
		if candidate.ID == "deeplink" {
			action = candidate
		}
	}
	if action.Run == nil {
		t.Fatal("deeplink action missing")
	}
	host := &actionHost{}
	req := tool.ActionRequest{
		Selection: " a&b#c ",
		Config:    controller.DeepLinkConfig("https://example.com/search?q={selection}"),
	}
	if err := action.Run(req, host); err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(host.opened)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Query().Get("q") != " a&b#c " {
		t.Fatalf("opened = %q", host.opened)
	}

	host.err = errors.New("no handler")
	if err := action.Run(req, host); !errors.Is(err, host.err) {
		t.Fatalf("open failure = %v", err)
	}
	host.err = nil
	host.opened = ""
	if err := action.Run(tool.ActionRequest{Selection: "x", Config: controller.DeepLinkConfig("file:///tmp/{selection}")}, host); err == nil {
		t.Fatal("unsafe template accepted")
	}
	if host.opened != "" {
		t.Fatalf("unsafe URL opened: %q", host.opened)
	}
}
