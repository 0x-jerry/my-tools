package vocab

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

func (p *vocabPage) editorCard(width func() float32) {
	components.SideCard(width, func() {
		components.CardHeader(func() {
			components.Text(func() string {
				if p.sig.snap.Get().SelectedID == 0 {
					return "新增词条"
				}
				return "编辑词条"
			}, components.TextHeading)
			components.Spacer()
			ui.Show(func() bool { return p.sig.snap.Get().SelectedID != 0 }, func() {
				components.Row(components.Layout{GapPX: 4}, func() {
					components.IconButton(components.IconButtonProps{
						Label:    "上一个词条",
						Icon:     components.ChevronLeftIcon(),
						Size:     30,
						Disabled: func() bool { return !p.canGoPrevious() },
						OnClick:  func() { p.switchEntry(-1) },
					})
					components.IconButton(components.IconButtonProps{
						Label:    "下一个词条",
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
					Label: "词条",
					Children: func() {
						components.TextInput(components.TextInputProps{
							Value:       p.sig.term,
							Label:       "词条输入框",
							Placeholder: "输入英文单词或生僻汉字",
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
					Label: "字典来源",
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
									Value:   p.sig.adapter,
									Options: p.adapterOpts,
									Label:   "选择字典来源",
								})
							})
							components.Button(components.ButtonProps{
								Label:    "重新查询",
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
					Label:    "删除",
					Variant:  components.ButtonDanger,
					Disabled: func() bool { return !p.sig.snap.Get().CanDelete },
					OnClick:  p.deleteSelected,
				})
			})
			components.Spacer()
			components.Button(components.ButtonProps{
				Label:   "重置",
				Variant: components.ButtonGhost,
				OnClick: p.resetDraft,
			})
			ui.Show(func() bool { return p.sig.snap.Get().SelectedID == 0 }, func() {
				components.Button(components.ButtonProps{
					Label:    "保存",
					Variant:  components.ButtonPrimary,
					Disabled: func() bool { return !p.sig.snap.Get().CanSave },
					OnClick:  p.save,
				})
			}, func() {
				components.Button(components.ButtonProps{
					Label:    "更新",
					Variant:  components.ButtonPrimary,
					Disabled: func() bool { return !p.sig.snap.Get().CanSave },
					OnClick:  p.save,
				})
			})
		})
	})
}

func (p *vocabPage) actionHint() string {
	if p.sig.snap.Get().SelectedID == 0 {
		return "确认无误后点击保存。"
	}
	return "确认无误后点击更新。"
}
