package content

import (
	"strconv"

	"my-tools/internal/components"
)

func (st *state) renderNewChatModal() {
	m := st.m
	components.ModalDialog(components.ModalDialogProps{
		Open:         st.chats.newChatOpen,
		Width:        360,
		Title:        func() string { return m.LlmChatNew() },
		CancelLabel:  m.LlmCancel(),
		ConfirmLabel: m.LlmNewChatStart(),
		OnConfirm: func() {
			promptID, err := strconv.ParseInt(st.chats.newPrompt.Peek(), 10, 64)
			if err != nil || promptID == 0 {
				return
			}
			_, _ = st.ctrl.NewChat(m.LlmChatUntitled(), promptID)
		},
		Children: func() {
			components.Select(components.SelectProps{
				Value:       st.chats.newPrompt,
				Label:       m.LlmPromptSelect(),
				Placeholder: m.LlmPromptSelect(),
				EmptyText:   m.LlmPromptListEmpty(),
				FillWidth:   true,
				OptionsFunc: func() []components.SelectOption {
					prompts := st.prompts.list.Get()
					options := make([]components.SelectOption, 0, len(prompts))
					for _, p := range prompts {
						options = append(options, components.SelectOption{
							Value: strconv.FormatInt(p.ID, 10), Label: p.DisplayName(),
						})
					}
					return options
				},
			})
		},
	})
}

func (st *state) renderRenameModal() {
	m := st.m
	components.ModalDialog(components.ModalDialogProps{
		Open: st.chats.renaming, Title: func() string { return m.LlmChatRenameTitle() },
		CancelLabel: m.LlmCancel(), ConfirmLabel: m.LlmChatRename(),
		OnConfirm: func() {
			_ = st.ctrl.RenameChat(st.chats.renameID.Peek(), st.chats.renameTxt.Peek())
		},
		Children: func() {
			components.TextInput(components.TextInputProps{Value: st.chats.renameTxt, Label: m.LlmChatRenameLabel()})
		},
	})
}
