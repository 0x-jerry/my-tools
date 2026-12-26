package vocab

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tools/vocab"
)

func (p *vocabPage) listCard() {
	components.CardFill(func() {
		components.Row(components.Layout{
			Fill:      true,
			FillWidth: true,
			Between:   true,
			Wrap:      true,
			PadTop:    14,
			PadRight:  16,
			PadBottom: 12,
			PadLeft:   18,
			GapPX:     10,
		}, func() {
			components.Text("词条库", components.TextHeading)
			components.Row(components.Layout{
				Wrap:  true,
				GapPX: 8,
			}, func() {
				size := ui.Current().Size()
				components.SearchInput(components.SearchInputProps{
					Value:       p.sig.query,
					Label:       "搜索输入框",
					Placeholder: "搜索词、读音或释义",
					Width: func() float32 {
						if size.Get().Width < 1280 {
							return 150
						}
						return 176
					},
					OnChange: func() {
						p.ctrl.SetQuery(p.sig.query.Peek())
						p.sig.page.Set(1)
					},
				})
				components.DatePicker(components.DatePickerProps{
					Value: p.sig.date,
					Dates: func() []string { return p.sig.dates.Get() },
					Label: "按日期筛选",
				})
				components.Button(components.ButtonProps{
					Label:   "新增",
					Variant: components.ButtonSecondary,
					Icon:    components.PlusIcon(),
					OnClick: p.newDraft,
				})
			})
		})
		components.Column(components.Layout{
			FillWidth: true,
			Grow:      true,
			PadLeft:   18,
			PadRight:  18,
			PadBottom: 16,
			GapPX:     0,
		}, func() {
			p.entryList()
			p.pagination()
		})
	})
}

func (p *vocabPage) entryList() {
	components.List(components.ListProps[vocab.Entry, int64]{
		Items:     p.sig.paged.Get,
		Key:       func(e vocab.Entry) int64 { return e.ID },
		Selected:  p.sig.selected,
		RowLabel:  func(e vocab.Entry) string { return e.Term },
		Label:     "词条列表",
		EmptyText: "没有符合条件的词条，试试其他日期或关键词。",
		OnActivate: func(e vocab.Entry) {
			if !p.selectEntry(e.ID) && p.sig.selected.Peek() != p.ctrl.State().SelectedID {
				p.sig.selected.Set(p.ctrl.State().SelectedID)
			}
		},
		Row: func(e vocab.Entry, _ ui.ListRow) {
			meaning := ""
			if len(e.Definitions) > 0 {
				meaning = e.Definitions[0].Meaning
			}
			components.EntryRow(components.EntryRowProps{
				Term:     e.Term,
				Phonetic: e.Phonetic,
				Meaning:  meaning,
				Selected: func() bool { return p.sig.selected.Get() == e.ID },
			})
		},
	})
}

func (p *vocabPage) pagination() {
	components.Pagination(components.PaginationProps{
		Page:       p.sig.page,
		PageSize:   p.sig.pageSize,
		TotalPages: p.totalPages,
		Summary:    p.pageSummary,
		OnPage: func(page int) {
			total := p.totalPagesPeek()
			if page < 1 {
				page = 1
			}
			if page > total {
				page = total
			}
			p.sig.page.Set(page)
		},
	})
}
