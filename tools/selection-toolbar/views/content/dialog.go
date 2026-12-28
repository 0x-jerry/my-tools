package content

import (
	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/locales"
)

func renderEditorDialog(st *formState, m locales.Messages) {
	components.ModalDialog(components.ModalDialogProps{
		Open: st.editorOpen,
		Title: func() string {
			if st.editingIndex >= 0 {
				return m.SelectionToolbarConfigEditItemTitle()
			}
			return m.SelectionToolbarConfigAddItemTitle()
		},
		CancelLabel:  m.SelectionToolbarConfigCancel(),
		ConfirmLabel: m.SelectionToolbarConfigSave(),
		OnConfirm:    st.submitEditor,
		Children: func() {
			components.FormRow(components.FormRowProps{
				Label: m.SelectionToolbarConfigItemIcon(),
				Children: func() {
					components.IconPicker(components.IconPickerProps{
						Value:        st.editorIcon,
						Label:        m.SelectionToolbarConfigIconPicker(),
						DefaultLabel: m.SelectionToolbarConfigIconDefault(),
					})
				},
			})
			components.FormRow(components.FormRowProps{
				Label: m.SelectionToolbarConfigItemLabel(),
				Children: func() {
					components.TextInput(components.TextInputProps{
						Value:       st.editorLabel,
						Label:       m.SelectionToolbarConfigItemLabelInput(),
						Placeholder: m.SelectionToolbarConfigItemLabel(),
					})
				},
			})
			components.FormRow(components.FormRowProps{
				Label: m.SelectionToolbarConfigItemDescription(),
				Children: func() {
					components.TextInput(components.TextInputProps{
						Value:       st.editorDescription,
						Label:       m.SelectionToolbarConfigItemDescriptionInput(),
						Placeholder: m.SelectionToolbarConfigItemDescriptionPlaceholder(),
					})
				},
			})
			components.FormRow(components.FormRowProps{
				Label: m.SelectionToolbarConfigItemLink(),
				Children: func() {
					components.TextInput(components.TextInputProps{
						Value:       st.editorLink,
						Label:       m.SelectionToolbarConfigItemLinkInput(),
						Placeholder: m.SelectionToolbarConfigLinkPlaceholder("{selection}"),
					})
				},
			})
		},
	})
}
