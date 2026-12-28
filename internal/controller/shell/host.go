package shell

import (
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
	h.shell.confirm(req, onConfirm)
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
	return h.shell.env.Audio
}

func (h shellHost) OpenLink(raw string) bool {
	return h.shell.OpenLink(raw)
}

func (h shellHost) OpenExternal(raw string) error {
	return h.shell.openExternalURL(raw)
}

func (h shellHost) ActionCatalog() tool.ActionCatalog {
	return actionCatalog{shell: h.shell}
}

func (h shellHost) Settings() *appsettings.Controller {
	return h.shell.env.Settings
}

func (s *Shell) openTool(id string, apply func(tool.Controller)) {
	if !s.registry.IsEnabled(id) {
		return
	}
	s.showMain()
	if s.confirmOpen.Peek() || len(s.pendingTools) > 0 {
		s.queueTool(id, apply)
		return
	}
	s.openToolNow(id, apply)
}

func (s *Shell) queueTool(id string, apply func(tool.Controller)) {
	for i := range s.pendingTools {
		if s.pendingTools[i].id == id {
			s.pendingTools[i].apply = apply
			return
		}
	}
	s.pendingTools = append(s.pendingTools, pendingTool{id: id, apply: apply})
}

func (s *Shell) openToolNow(id string, apply func(tool.Controller)) {
	if !s.registry.IsEnabled(id) {
		return
	}
	if current, ok := toolIDFromLocation(s.router.Path()); ok && current != id && s.dirtyTool(current) {
		req := s.leaveRequest(current)
		s.confirm(req, func() {
			s.openToolDirect(id, apply)
		})
		return
	}
	s.openToolDirect(id, apply)
}

func (s *Shell) openToolDirect(id string, apply func(tool.Controller)) {
	if s.router.Path() != "/tools/"+id {
		s.router.Push("/tools/" + id)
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
	ctrl, ok := s.registry.Loaded(id)
	return ok && ctrl.Dirty()
}

func (s *Shell) leaveRequest(id string) tool.ConfirmRequest {
	if ctrl, ok := s.registry.Loaded(id); ok {
		if confirmer, ok := ctrl.(tool.LeaveConfirmer); ok {
			return confirmer.LeaveConfirm()
		}
	}
	m := components.Messages()
	return tool.ConfirmRequest{Title: m.LeaveToolTitle(), Message: m.LeaveToolMessage()}
}

func (s *Shell) confirmClosed() {
	if s.confirmAction != nil {
		cancel := s.confirmCancel
		s.confirmAction = nil
		s.confirmCancel = nil
		if cancel != nil {
			cancel()
		}
	}
	if s.confirmOpen.Peek() || len(s.pendingTools) == 0 {
		return
	}
	pending := s.pendingTools
	s.pendingTools = nil
	for i, item := range pending {
		if s.confirmOpen.Peek() {
			s.pendingTools = append(pending[i:], s.pendingTools...)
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
