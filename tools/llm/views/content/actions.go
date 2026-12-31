package content

import "my-tools/internal/tool"

func (st *state) confirm(req tool.ConfirmRequest, action func()) {
	if st.host == nil {
		action()
		return
	}
	st.host.Confirm(req, action)
}

func (st *state) openChat(id int64) {
	st.ctrl.OpenChat(id)
}

func (st *state) selectPrompt(id int64) {
	st.prompts.saved.Set(false)
	if st.ctrl.Dirty() {
		st.confirm(tool.ConfirmRequest{
			Title: st.m.LlmLeaveTitle(), Message: st.m.LlmDiscardSwitch(),
			ConfirmLabel: st.m.LlmLeaveConfirm(), Danger: true,
		}, func() { st.ctrl.EditPromptDraft(id) })
		return
	}
	st.ctrl.EditPromptDraft(id)
}

func (st *state) newPrompt() {
	st.prompts.saved.Set(false)
	if st.ctrl.Dirty() {
		st.confirm(tool.ConfirmRequest{
			Title: st.m.LlmLeaveTitle(), Message: st.m.LlmDiscardSwitch(),
			ConfirmLabel: st.m.LlmLeaveConfirm(), Danger: true,
		}, st.ctrl.NewPromptDraft)
		return
	}
	st.ctrl.NewPromptDraft()
}

func (st *state) selectProvider(id int64) {
	st.providers.saved.Set(false)
	if st.ctrl.Dirty() {
		st.confirm(tool.ConfirmRequest{
			Title: st.m.LlmLeaveTitle(), Message: st.m.LlmDiscardSwitch(),
			ConfirmLabel: st.m.LlmLeaveConfirm(), Danger: true,
		}, func() { st.ctrl.EditProviderDraft(id) })
		return
	}
	st.ctrl.EditProviderDraft(id)
}

func (st *state) newProvider() {
	st.providers.saved.Set(false)
	if st.ctrl.Dirty() {
		st.confirm(tool.ConfirmRequest{
			Title: st.m.LlmLeaveTitle(), Message: st.m.LlmDiscardSwitch(),
			ConfirmLabel: st.m.LlmLeaveConfirm(), Danger: true,
		}, st.ctrl.NewProviderDraft)
		return
	}
	st.ctrl.NewProviderDraft()
}
