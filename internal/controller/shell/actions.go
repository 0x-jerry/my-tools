package shell

import (
	"fmt"

	"my-tools/internal/tool"
	"my-tools/locales"
)

const CopyActionID = "system/copy"

type actionCatalog struct {
	shell *Shell
}

func (c actionCatalog) Actions() []tool.ActionInfo {
	actions := []tool.ActionInfo{{
		ID:          CopyActionID,
		Name:        locales.CopyActionName,
		Description: locales.CopyActionDescription,
	}}
	if c.shell != nil && c.shell.core.registry != nil {
		actions = append(actions, c.shell.core.registry.Actions()...)
	}
	return actions
}

func (c actionCatalog) Invoke(id string, req tool.ActionRequest) error {
	if id == CopyActionID {
		if c.shell == nil || c.shell.actions.copyText == nil {
			return fmt.Errorf("clipboard unavailable")
		}
		if req.Selection == "" {
			return nil
		}
		return c.shell.actions.copyText(req.Selection)
	}
	if c.shell == nil || c.shell.core.registry == nil {
		return tool.ErrActionUnavailable
	}
	return c.shell.core.registry.InvokeAction(id, req, c.shell.core.host)
}

func (s *Shell) openExternalURL(raw string) error {
	if err := tool.ValidateExternalURL(raw); err != nil {
		return err
	}
	if s.actions.openExternal == nil {
		return fmt.Errorf("external links unavailable")
	}
	return s.actions.openExternal(raw)
}
