package views

import (
	"strconv"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tools/vocab"
)

// Vocab builds the vocabulary page for a controller. confirm is supplied by
// the shell so tests can stub native dialogs.
func Vocab(ctrl *vocab.Controller, confirm func(title, message string) bool) func() {
	if confirm == nil {
		confirm = func(string, string) bool { return true }
	}
	return func() {
		c := ui.Current()
		initial := ctrl.State()
		snap := ui.NewSignalFunc(initial, nil)
		term := ui.NewSignal(initial.Term)
		adapter := ui.NewSignal(initial.AdapterID)
		query := ui.NewSignal(initial.Query)
		entries := ui.NewSignalFunc(initial.Entries, nil)
		selected := ui.NewSignal(initial.SelectedID)

		adapterOptions := make([]string, 0, len(initial.Adapters))
		adapterNames := make(map[string]string, len(initial.Adapters))
		for _, a := range initial.Adapters {
			adapterOptions = append(adapterOptions, a.ID)
			adapterNames[a.ID] = a.Name
		}
		nameOf := func(id string) string {
			if name, ok := adapterNames[id]; ok {
				return name
			}
			return id
		}

		apply := func(s vocab.State) {
			snap.Set(s)
			if term.Peek() != s.Term {
				term.Set(s.Term)
			}
			if adapter.Peek() != s.AdapterID {
				adapter.Set(s.AdapterID)
			}
			if query.Peek() != s.Query {
				query.Set(s.Query)
			}
			entries.Set(s.Entries)
			if selected.Peek() != s.SelectedID {
				selected.Set(s.SelectedID)
			}
		}

		var disposed atomic.Bool
		refresh := func() {
			if disposed.Load() {
				return
			}
			apply(ctrl.State())
		}
		unwatch := ctrl.Watch(func() { c.Post(refresh) })
		ui.OnCleanup(func() {
			disposed.Store(true)
			unwatch()
		})
		apply(ctrl.State())

		selectEntry := func(id int64) {
			st := ctrl.State()
			if st.SelectedID == id && id != 0 {
				return
			}
			if ctrl.Dirty() && !confirm("放弃未保存的修改", "当前修改尚未保存，确定切换词条吗？") {
				if selected.Peek() != st.SelectedID {
					selected.Set(st.SelectedID)
				}
				return
			}
			_ = ctrl.SelectEntry(id)
		}
		ui.Watch(selected.Get, func(id, _ int64) {
			if id == 0 {
				return
			}
			st := ctrl.State()
			if id == st.SelectedID {
				return
			}
			selectEntry(id)
		})

		newDraft := func() {
			if ctrl.Dirty() && !confirm("放弃未保存的修改", "当前修改尚未保存，确定新增词条吗？") {
				return
			}
			ctrl.NewDraft()
		}
		save := func() {
			_, _ = ctrl.Save()
		}
		cancel := func() {
			if ctrl.Dirty() && !confirm("放弃未保存的修改", "确定放弃当前修改吗？") {
				return
			}
			ctrl.CancelEdit()
		}
		remove := func() {
			if !ctrl.State().CanDelete {
				return
			}
			if !confirm("删除词条", "确定删除这条词条吗？删除后无法恢复。") {
				return
			}
			_ = ctrl.DeleteSelected()
		}
		preview := renderVocabPreview(snap)

		components.Row(components.Layout{Fill: true, Grow: true, Gap: components.SpaceLarge, Padding: components.SpaceLarge}, func() {
			components.CardFill(func() {
				components.Row(components.Layout{Fill: true, Gap: components.SpaceMedium}, func() {
					components.Column(components.Layout{Grow: true, Gap: components.SpaceSmall}, func() {
						components.Row(components.Layout{Gap: components.SpaceSmall}, func() {
							components.Text("词条", components.TextHeading)
							components.Badge(func() string {
								return strconv.Itoa(len(entries.Get())) + " 条"
							}, components.BadgeNeutral)
						})
						components.TextInput(components.TextInputProps{
							Value:       query,
							Label:       "搜索输入框",
							Placeholder: "搜索词、读音或释义",
							OnChange: func() {
								ctrl.SetQuery(query.Peek())
							},
						})
					})
					components.Button(components.ButtonProps{
						Label:   "新增",
						Variant: components.ButtonPrimary,
						OnClick: newDraft,
					})
				})
				components.Divider()
				components.List(components.ListProps[vocab.Entry, int64]{
					Items:      entries,
					Key:        func(e vocab.Entry) int64 { return e.ID },
					Selected:   selected,
					EmptyGlyph: "Aa",
					EmptyTitle: "开始积累你的词汇本",
					EmptyText:  "还没有词条，输入一个词开始查询。",
					OnActivate: func(e vocab.Entry) {
						selectEntry(e.ID)
					},
					Row: func(e vocab.Entry) {
						components.Column(components.Layout{Gap: components.SpaceSmall}, func() {
							components.Row(components.Layout{Fill: true, Gap: components.SpaceSmall}, func() {
								components.Text(e.Term, components.TextStrong)
								components.Spacer()
								components.Badge(nameOf(e.AdapterID), components.BadgeNeutral)
							})
							meta := e.Phonetic
							if len(e.Definitions) > 0 {
								meaning := e.Definitions[0].Meaning
								if meta != "" {
									meta += " · "
								}
								meta += meaning
							}
							if meta == "" {
								meta = "（无读音或释义）"
							}
							components.Text(meta, components.TextCaption)
						})
					},
				})
			})

			components.CardFill(func() {
				components.Scroll(components.Layout{Fill: true, Grow: true, Gap: components.SpaceMedium}, func() {
					components.Column(components.Layout{Gap: 2}, func() {
						components.Text(func() string {
							if snap.Get().SelectedID == 0 {
								return "新增词条"
							}
							return "编辑词条"
						}, components.TextHeading)
						components.Text(func() string {
							if snap.Get().SelectedID == 0 {
								return "输入词条后自动查询，确认预览再保存。"
							}
							return "修改后保存更新，或取消恢复已存内容。"
						}, components.TextCaption)
					})

					ui.Show(func() bool { return snap.Get().Message != "" }, func() {
						components.Alert(func() string { return snap.Get().Message }, components.AlertError)
					})

					components.Field(components.FieldProps{
						Label: "词条",
						Children: func() {
							components.TextInput(components.TextInputProps{
								Value:       term,
								Label:       "词条输入框",
								Placeholder: "输入英文单词或单个汉字",
								OnChange: func() {
									ctrl.SetTerm(term.Peek())
								},
								OnSubmit: func() {
									ctrl.Requery()
								},
							})
						},
					})

					components.Field(components.FieldProps{
						Label: "字典来源",
						Children: func() {
							components.Select(components.SelectProps{
								Value:   adapter,
								Label:   "选择字典来源",
								Options: adapterOptions,
								Name:    nameOf,
								OnChange: func() {
									ctrl.SetAdapter(adapter.Peek())
								},
							})
						},
					})

					components.Row(components.Layout{Fill: true, Gap: components.SpaceSmall}, func() {
						components.Button(components.ButtonProps{
							Label:    "重新查询",
							Variant:  components.ButtonSecondary,
							Disabled: func() bool { return !snap.Get().CanRequery },
							OnClick:  func() { ctrl.Requery() },
						})
						ui.Show(func() bool { return snap.Get().SelectedID == 0 }, func() {
							components.Button(components.ButtonProps{
								Label:    "保存",
								Variant:  components.ButtonPrimary,
								Disabled: func() bool { return !snap.Get().CanSave },
								OnClick:  save,
							})
						}, func() {
							components.Button(components.ButtonProps{
								Label:    "更新",
								Variant:  components.ButtonPrimary,
								Disabled: func() bool { return !snap.Get().CanSave },
								OnClick:  save,
							})
						})
						components.Button(components.ButtonProps{
							Label:   "取消",
							Variant: components.ButtonGhost,
							OnClick: cancel,
						})
						components.Spacer()
						components.Button(components.ButtonProps{
							Label:    "删除",
							Variant:  components.ButtonDanger,
							Disabled: func() bool { return !snap.Get().CanDelete },
							OnClick:  remove,
						})
					})

					components.Divider()

					ui.Show(func() bool { return snap.Get().PreviewStatus == vocab.PreviewIdle }, func() {
						components.EmptyState(components.EmptyStateProps{
							Glyph:   "Aa",
							Title:   "准备查询",
							Message: "输入单词或汉字后会自动查询。",
						})
					})
					ui.Show(func() bool { return snap.Get().PreviewStatus == vocab.PreviewQuerying }, func() {
						components.Alert(func() string {
							return "正在通过 " + snap.Get().PreviewAdapterName + " 查询…"
						}, components.AlertInfo)
					})
					ui.Show(func() bool { return snap.Get().PreviewStatus == vocab.PreviewNotFound }, func() {
						components.Alert(func() string {
							return "未收录：" + snap.Get().PreviewAdapterName + " 没有找到这个词条，可以切换来源或重试。"
						}, components.AlertInfo)
					})
					ui.Show(func() bool { return snap.Get().PreviewStatus == vocab.PreviewError }, func() {
						components.Alert(func() string { return snap.Get().PreviewError }, components.AlertError)
					})
					ui.Show(func() bool { return snap.Get().PreviewStatus == vocab.PreviewSuccess }, preview)
				})
			})
		})
	}
}
