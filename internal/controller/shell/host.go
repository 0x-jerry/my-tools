package shell

import (
	"net/url"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
)

type pendingTool struct {
	id    string
	apply func(tool.Controller)
}

type shellHost struct {
	shell *Shell
}

func (h shellHost) Confirm(req tool.ConfirmRequest, onConfirm func()) {
	h.shell.confirm.handler(req, onConfirm)
}

func (h shellHost) OpenTool(id string, apply func(tool.Controller)) {
	h.shell.openTool(id, apply)
}

func (h shellHost) Activate() {
	h.shell.Activate()
}

func (h shellHost) CloseTray() {
	h.shell.closeTray()
}

func (h shellHost) Audio() tool.AudioPlayer {
	return h.shell.core.env.Audio
}

func (h shellHost) OpenLink(raw string) bool {
	return h.shell.OpenLink(raw)
}

func (h shellHost) OpenExternal(raw string) error {
	return h.shell.openExternalURL(raw)
}

func (h shellHost) OpenSettings(section string) {
	target := "/settings"
	if section != "" {
		target += "?section=" + url.QueryEscape(section)
	}
	h.shell.showMain()
	h.shell.core.router.Push(target)
}

func (h shellHost) ActionCatalog() tool.ActionCatalog {
	return actionCatalog{shell: h.shell}
}

func (h shellHost) Settings() *appsettings.Controller {
	return h.shell.core.env.Settings
}

func (s *Shell) openTool(id string, apply func(tool.Controller)) {
	if !s.core.registry.IsEnabled(id) {
		return
	}
	s.showMain()
	if s.confirm.open.Peek() || len(s.confirm.pending) > 0 {
		s.queueTool(id, apply)
		return
	}
	s.openToolNow(id, apply)
}

func (s *Shell) queueTool(id string, apply func(tool.Controller)) {
	for i := range s.confirm.pending {
		if s.confirm.pending[i].id == id {
			s.confirm.pending[i].apply = apply
			return
		}
	}
	s.confirm.pending = append(s.confirm.pending, pendingTool{id: id, apply: apply})
}

func (s *Shell) openToolNow(id string, apply func(tool.Controller)) {
	if !s.core.registry.IsEnabled(id) {
		return
	}
	if current, ok := toolIDFromLocation(s.core.router.Path()); ok && current != id && s.dirtyTool(current) {
		req := s.leaveRequest(current)
		s.confirm.handler(req, func() {
			s.openToolDirect(id, apply)
		})
		return
	}
	s.openToolDirect(id, apply)
}

func (s *Shell) openToolDirect(id string, apply func(tool.Controller)) {
	if s.core.router.Path() != "/tools/"+id {
		s.core.router.Push("/tools/" + id)
	}
	holder := s.loadTool(id)
	if holder.err != "" {
		return
	}
	if apply != nil {
		apply(holder.ctrl)
	}
}

func (s *Shell) dirtyTool(id string) bool {
	ctrl, ok := s.core.registry.Loaded(id)
	return ok && ctrl.Dirty()
}

func (s *Shell) leaveRequest(id string) tool.ConfirmRequest {
	if ctrl, ok := s.core.registry.Loaded(id); ok {
		if confirmer, ok := ctrl.(tool.LeaveConfirmer); ok {
			return confirmer.LeaveConfirm()
		}
	}
	m := components.Messages()
	return tool.ConfirmRequest{Title: m.LeaveToolTitle(), Message: m.LeaveToolMessage()}
}

func (s *Shell) confirmClosed() {
	if s.confirm.action != nil {
		cancel := s.confirm.cancel
		s.confirm.action = nil
		s.confirm.cancel = nil
		if cancel != nil {
			cancel()
		}
	}
	if s.confirm.open.Peek() || len(s.confirm.pending) == 0 {
		return
	}
	pending := s.confirm.pending
	s.confirm.pending = nil
	for i, item := range pending {
		if s.confirm.open.Peek() {
			s.confirm.pending = append(pending[i:], s.confirm.pending...)
			return
		}
		s.openToolNow(item.id, item.apply)
	}
}

type ctrlHolder struct {
	ctrl tool.Controller
	err  string
}

func (s *Shell) loadTool(id string) *ctrlHolder {
	ctrl, err := s.LoadTool(id)
	if err != nil {
		return &ctrlHolder{err: err.Error()}
	}
	return &ctrlHolder{ctrl: ctrl}
}
