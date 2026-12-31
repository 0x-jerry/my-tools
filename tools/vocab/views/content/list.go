package content

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/vocab/controller"
)

func (p *vocabPage) listCard() {
	m := toolMessages()
	shared := components.Messages()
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
			components.Row(components.Layout{Gap: components.SpaceSmall}, func() {
				components.Text(m.VocabListHeading(), components.TextHeading)
				components.Text(p.countLabel, components.TextMuted)
			})
			components.Row(components.Layout{
				Wrap:  true,
				GapPX: 8,
			}, func() {
				size := ui.Current().Size()
				components.SearchInput(components.SearchInputProps{
					Value:       p.sig.query,
					Label:       m.VocabSearchLabel(),
					Placeholder: m.VocabSearchPlaceholder(),
					Width: func() float32 {
						if size.Get().Width < 1280 {
							return 150
						}
						return 176
					},
					OnChange: func() {
						p.ctrl.SetQuery(p.sig.query.Peek())
					},
				})
				components.DatePicker(components.DatePickerProps{
					Value: p.sig.date,
					Dates: func() []string { return p.sig.dates.Get() },
					Label: shared.DateFilterLabel(),
				})
				components.Button(components.ButtonProps{
					Label:   m.VocabNewButton(),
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
	m := toolMessages()
	components.List(components.ListProps[controller.EntrySummary, int64]{
		Items:     p.sig.entries.Get,
		Key:       func(e controller.EntrySummary) int64 { return e.ID },
		Selected:  p.sig.selected,
		RowLabel:  func(e controller.EntrySummary) string { return e.Term },
		Label:     m.VocabListLabel(),
		EmptyText: m.VocabListEmpty(),
		OnActivate: func(e controller.EntrySummary) {
			if !p.ctrl.Dirty() {
				p.selectEntry(e.ID, nil)
			}
		},
		Row: func(e controller.EntrySummary, _ ui.ListRow) {
			meaning := e.Meaning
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
