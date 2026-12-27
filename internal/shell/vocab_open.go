package shell

import (
	"fmt"
	"strings"

	"my-tools/internal/components"
	"my-tools/internal/tools/vocab"
)

// OpenVocabDraft opens a new draft for a term from outside the vocabulary page.
func (s *Shell) OpenVocabDraft(raw string) {
	term := strings.TrimSpace(raw)
	if term == "" {
		return
	}
	s.showMain()
	if s.confirmOpen.Peek() || s.hasPendingVocab {
		s.pendingVocab = term
		s.hasPendingVocab = true
		return
	}
	s.openVocabDraft(term)
}

func (s *Shell) confirmClosed() {
	if s.confirmOpen.Peek() || !s.hasPendingVocab {
		return
	}
	term := s.pendingVocab
	s.pendingVocab = ""
	s.hasPendingVocab = false
	s.openVocabDraft(term)
}

// openVocabDraft sends a term from the quick-add panel to the vocabulary page.
func (s *Shell) openVocabDraft(raw string) {
	term := strings.TrimSpace(raw)
	if term == "" {
		return
	}
	s.showMain()
	if s.router.Path() == "/tools/vocab" {
		s.startVocabDraft(term)
		return
	}
	if s.dirtyAt(s.router.Path()) {
		s.confirm(components.ConfirmRequest{
			Title:   "离开工具",
			Message: "有未保存的修改，确定离开吗？",
		}, func() {
			s.goToVocab()
			s.startVocabDraft(term)
		})
		return
	}
	s.goToVocab()
	s.startVocabDraft(term)
}

func (s *Shell) goToVocab() {
	s.skipPrompt = true
	defer func() { s.skipPrompt = false }()
	s.router.Push("/tools/vocab")
}

func (s *Shell) startVocabDraft(term string) {
	holder := s.loadTool("vocab")
	if holder.err != "" {
		return
	}
	ctrl, ok := holder.ctrl.(*vocab.Controller)
	if !ok {
		return
	}
	apply := func() { ctrl.BeginDraft(term) }
	if ctrl.Dirty() {
		s.confirm(components.ConfirmRequest{
			Title:   "放弃未保存的修改",
			Message: fmt.Sprintf("当前词条有未保存的修改，确定用「%s」新建词条吗？", term),
		}, apply)
		return
	}
	apply()
}
