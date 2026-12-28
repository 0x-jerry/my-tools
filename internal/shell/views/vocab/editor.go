package vocab

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

func (p *vocabPage) editorCard(width func() float32) {
	m := components.Messages()
	components.SideCard(width, func() {
		components.CardHeader(func() {
			components.Text(func() string {
				if p.sig.snap.Get().SelectedID == 0 {
					return m.VocabNewEntry()
				}
				return m.VocabEditEntry()
			}, components.TextHeading)
			components.Spacer()
			ui.Show(func() bool { return p.sig.snap.Get().SelectedID != 0 }, func() {
				components.Row(components.Layout{GapPX: 4}, func() {
					components.IconButton(components.IconButtonProps{
						Label:    m.VocabPrevEntry(),
						Icon:     components.ChevronLeftIcon(),
						Size:     30,
						Disabled: func() bool { return !p.canGoPrevious() },
						OnClick:  func() { p.switchEntry(-1) },
					})
					components.IconButton(components.IconButtonProps{
						Label:    m.VocabNextEntry(),
						Icon:     components.ChevronRightIcon(),
						Size:     30,
						Disabled: func() bool { return !p.canGoNext() },
						OnClick:  func() { p.switchEntry(1) },
					})
				})
			})
		})
		components.Scroll(components.Layout{
			GapPX:     14,
			PadTop:    16,
			PadRight:  18,
			PadBottom: 20,
			PadLeft:   18,
		}, func() {
			ui.Show(func() bool { return p.sig.snap.Get().Message != "" }, func() {
				components.Alert(func() string {
					return p.sig.snap.Get().Message
				}, components.AlertError)
			})
			components.Column(components.Layout{
				FillWidth: true,
				GapPX:     12,
			}, func() {
				components.Field(components.FieldProps{
					Label: m.VocabEntryLabel(),
					Children: func() {
						components.TextInput(components.TextInputProps{
							Value:       p.sig.term,
							Label:       m.VocabEntryInputLabel(),
							Placeholder: m.VocabEntryPlaceholder(),
							OnChange: func() {
								p.ctrl.SetTerm(p.sig.term.Peek())
							},
							OnSubmit: func() {
								p.ctrl.Requery()
							},
						})
					},
				})
				components.Field(components.FieldProps{
					Label: m.VocabDictionarySource(),
					Children: func() {
						components.Row(components.Layout{
							FillWidth: true,
							GapPX:     7,
						}, func() {
							components.Column(components.Layout{
								Grow:      true,
								FillWidth: true,
							}, func() {
								components.CustomSelect(components.CustomSelectProps{
									Value: p.sig.adapter,
									OptionsFunc: func() []components.SelectOption {
										return p.adapterOptions(p.sig.snap.Get().Adapters, components.Messages())
									},
									Label:       m.VocabChooseSource(),
									Placeholder: m.VocabDictionaryPlaceholder(),
									EmptyText:   m.VocabDictionaryEmptyHint(),
								})
							})
							components.Button(components.ButtonProps{
								Label:    m.VocabRequery(),
								Variant:  components.ButtonSecondary,
								Disabled: func() bool { return !p.sig.snap.Get().CanRequery },
								OnClick:  func() { p.ctrl.Requery() },
							})
						})
					},
				})
				components.FormNote(components.FormNoteProps{
					Text: p.actionHint,
				})
			})
			components.Divider()
			p.preview()
		})
		components.CardFooter(func() {
			ui.Show(func() bool { return p.sig.snap.Get().SelectedID != 0 }, func() {
				components.Button(components.ButtonProps{
					Label:    m.VocabDelete(),
					Variant:  components.ButtonDanger,
					Disabled: func() bool { return !p.sig.snap.Get().CanDelete },
					OnClick:  p.deleteSelected,
				})
			})
			components.Spacer()
			components.Button(components.ButtonProps{
				Label:   m.VocabReset(),
				Variant: components.ButtonGhost,
				OnClick: p.resetDraft,
			})
			ui.Show(func() bool { return p.sig.snap.Get().SelectedID == 0 }, func() {
				components.Button(components.ButtonProps{
					Label:    m.VocabSave(),
					Variant:  components.ButtonPrimary,
					Disabled: func() bool { return !p.sig.snap.Get().CanSave },
					OnClick:  p.save,
				})
			}, func() {
				components.Button(components.ButtonProps{
					Label:    m.VocabUpdate(),
					Variant:  components.ButtonPrimary,
					Disabled: func() bool { return !p.sig.snap.Get().CanSave },
					OnClick:  p.save,
				})
			})
		})
	})
}

func (p *vocabPage) actionHint() string {
	m := components.Messages()
	if p.sig.snap.Get().SelectedID == 0 {
		return m.VocabHintSave()
	}
	return m.VocabHintUpdate()
}
