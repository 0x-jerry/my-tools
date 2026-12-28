package vocab

import (
	"strings"

	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab/controller"
	"my-tools/internal/tools/vocab/locales"
)

// OpenDraft starts a new draft for term, confirming before replacing unsaved changes.
func OpenDraft(ctrl *controller.Controller, term string, host tool.Host) {
	term = strings.TrimSpace(term)
	if term == "" || ctrl == nil {
		return
	}
	apply := func() { ctrl.BeginDraft(term) }
	if ctrl.Dirty() && host != nil {
		host.Confirm(tool.ConfirmRequest{
			Title:   locales.VocabConfirmDiscardTitle(),
			Message: locales.VocabDiscardReplace(term),
		}, apply)
		return
	}
	apply()
}
