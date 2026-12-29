package shell

import (
	"errors"
	"testing"

	"my-tools/internal/tool"
)

func TestSystemCopyActionUsesClipboard(t *testing.T) {
	var copied string
	copyErr := errors.New("clipboard busy")
	s := &Shell{actions: actionState{copyText: func(text string) error {
		copied = text
		return copyErr
	}}}
	catalog := actionCatalog{shell: s}
	actions := catalog.Actions()
	if len(actions) != 1 || actions[0].ID != CopyActionID || actions[0].Name() != "复制" || actions[0].Description() == "" {
		t.Fatalf("actions = %+v", actions)
	}
	if err := catalog.Invoke(CopyActionID, tool.ActionRequest{Selection: "a\nb"}); !errors.Is(err, copyErr) {
		t.Fatalf("invoke error = %v", err)
	}
	if copied != "a\nb" {
		t.Fatalf("copied = %q", copied)
	}
}

func TestActionCatalogCombinesSystemAndEnabledToolActions(t *testing.T) {
	reg, err := tool.NewRegistry(tool.Definition{
		ID: "demo", Name: func() string { return "Demo" }, Summary: func() string { return "demo" },
		Open: func(tool.Env) (tool.Controller, error) { return &demoController{}, nil },
		ToolbarActions: func(tool.Controller) []tool.ToolbarAction {
			return []tool.ToolbarAction{{
				ID: "run", Name: func() string { return "Run" }, Run: func(tool.ActionRequest, tool.Host) error { return nil },
			}}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	s := &Shell{core: coreState{registry: reg}}
	actions := actionCatalog{shell: s}.Actions()
	if len(actions) != 2 || actions[0].ID != CopyActionID || actions[1].ID != "tool/demo/run" {
		t.Fatalf("actions = %+v", actions)
	}
	if err := reg.SetEnabled("demo", false); err != nil {
		t.Fatal(err)
	}
	actions = actionCatalog{shell: s}.Actions()
	if len(actions) != 1 || actions[0].ID != CopyActionID {
		t.Fatalf("disabled tool action leaked: %+v", actions)
	}
}

type demoController struct{}

func (*demoController) Dirty() bool { return false }

func TestOpenExternalValidatesBeforeOpening(t *testing.T) {
	var opened string
	s := &Shell{actions: actionState{openExternal: func(raw string) error { opened = raw; return nil }}}
	if err := s.openExternalURL("https://example.com/?q=x"); err != nil || opened != "https://example.com/?q=x" {
		t.Fatalf("open err=%v opened=%q", err, opened)
	}
	opened = ""
	for _, raw := range []string{"mytools://tool/vocab", "file:///tmp/x", "javascript:alert(1)", "https://example.com/\n"} {
		if err := s.openExternalURL(raw); err == nil || opened != "" {
			t.Fatalf("accepted %q: err=%v opened=%q", raw, err, opened)
		}
	}
}
