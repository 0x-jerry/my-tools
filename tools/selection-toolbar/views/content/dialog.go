package content

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/controller"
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
				Label: m.SelectionToolbarConfigItemAction(),
				Children: func() {
					components.Select(components.SelectProps{
						Value:       st.editorAction,
						Label:       m.SelectionToolbarConfigActionSelect(),
						Placeholder: m.SelectionToolbarConfigActionPlaceholder(),
						FillWidth:   true,
						OptionsFunc: func() []components.SelectOption {
							items := actionOptions(st.catalog)
							options := make([]components.SelectOption, 0, len(items)+1)
							found := false
							for _, info := range items {
								if info.ID == st.editorAction.Peek() {
									found = true
								}
								if st.actionUsedElsewhere(info.ID) {
									continue
								}
								options = append(options, components.SelectOption{Value: info.ID, Label: actionName(info)})
							}
							if !found && st.editorAction.Peek() != "" {
								options = append(options, components.SelectOption{
									Value: st.editorAction.Peek(),
									Label: m.SelectionToolbarConfigActionUnavailableLabel() + " (" + st.editorAction.Peek() + ")",
								})
							}
							return options
						},
						OnChange: func() {
							if st.editorAction.Peek() != controller.DeepLinkActionID {
								st.editorTemplate.Set("")
							}
						},
					})
				},
			})
			ui.DynamicOn(st.editorAction.Get, func(action string) {
				if info, ok := findAction(st.catalog, action); ok {
					if description := actionDescription(info); description != "" {
						components.FormNote(components.FormNoteProps{Text: func() string { return description }})
					}
				}
			})
			ui.Show(func() bool { return st.editorAction.Get() == controller.DeepLinkActionID }, func() {
				components.FormRow(components.FormRowProps{
					Label: m.SelectionToolbarConfigItemTemplate(),
					Children: func() {
						components.TextInput(components.TextInputProps{
							Value:       st.editorTemplate,
							Label:       m.SelectionToolbarConfigItemTemplateInput(),
							Placeholder: m.SelectionToolbarConfigTemplatePlaceholder("{selection}"),
						})
					},
				})
				components.FormNote(components.FormNoteProps{Text: func() string { return m.SelectionToolbarConfigTemplateHint("{selection}") }})
			})
		},
	})
}
