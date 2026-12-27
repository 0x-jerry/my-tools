package vocab

import (
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab"
	"my-tools/locales"
)

type vocabSignals struct {
	snap       *ui.Signal[vocab.State]
	term       *ui.Signal[string]
	adapter    *ui.Signal[string]
	query      *ui.Signal[string]
	date       *ui.Signal[string]
	entries    *ui.Signal[[]vocab.Entry]
	allEntries *ui.Signal[[]vocab.Entry]
	dates      *ui.Signal[[]string]
	selected   *ui.Signal[int64]
	page       *ui.Signal[int]
	pageSize   *ui.Signal[string]
	paged      *ui.Memo[[]vocab.Entry]
	audioErr   *ui.Signal[string]
}

type vocabPage struct {
	ctrl    *vocab.Controller
	confirm components.ConfirmHandler
	audio   tool.AudioPlayer
	post    func(func())

	sig vocabSignals

	adapters        []vocab.AdapterOption
	adapterOpts     []components.SelectOption
	lastAudioKey    string
	ignoreSelection int64
}

func newVocabSignals(initial vocab.State) vocabSignals {
	return vocabSignals{
		snap:       ui.NewSignalFunc(initial, nil),
		term:       ui.NewSignal(initial.Term),
		adapter:    ui.NewSignal(initial.AdapterID),
		query:      ui.NewSignal(initial.Query),
		date:       ui.NewSignal(initial.Date),
		entries:    ui.NewSignalFunc(initial.Entries, nil),
		allEntries: ui.NewSignalFunc(initial.AllEntries, nil),
		dates:      ui.NewSignalFunc(initial.Dates, nil),
		selected:   ui.NewSignal(initial.SelectedID),
		page:       ui.NewSignal(1),
		pageSize:   ui.NewSignal("10"),
		audioErr:   ui.NewSignal(""),
	}
}

func newVocabPage(ctrl *vocab.Controller, confirm components.ConfirmHandler, audio tool.AudioPlayer, initial vocab.State) *vocabPage {
	if confirm == nil {
		confirm = func(_ components.ConfirmRequest, onConfirm func()) {
			if onConfirm != nil {
				onConfirm()
			}
		}
	}
	p := &vocabPage{
		ctrl:    ctrl,
		confirm: confirm,
		audio:   audio,
		sig:     newVocabSignals(initial),
	}
	p.adapters = append([]vocab.AdapterOption(nil), initial.Adapters...)
	p.sig.paged = ui.NewMemoFunc(p.slicePage, pageEqual)
	return p
}

// Vocab builds the vocabulary page for a controller. confirm and audio are
// supplied by the shell so tests can stub dialogs and playback.
func Vocab(ctrl *vocab.Controller, confirm components.ConfirmHandler, audio tool.AudioPlayer) func() {
	return func() {
		c := ui.Current()
		initial := ctrl.State()
		p := newVocabPage(ctrl, confirm, audio, initial)
		p.post = func(fn func()) { c.Post(fn) }

		var disposed atomic.Bool
		refresh := func() {
			if disposed.Load() {
				return
			}
			p.apply(ctrl.State())
		}
		unwatch := ctrl.Watch(func() { c.Post(refresh) })
		ui.OnCleanup(func() {
			disposed.Store(true)
			unwatch()
		})

		ui.Watch(p.sig.date.Get, func(value, _ string) {
			if ctrl.State().Date == value {
				return
			}
			ctrl.SetDate(value)
			p.sig.page.Set(1)
		})
		ui.Watch(p.sig.adapter.Get, func(value, _ string) {
			if ctrl.State().AdapterID == value {
				return
			}
			ctrl.SetAdapter(value)
		})
		ui.Watch(p.sig.pageSize.Get, func(string, string) {
			p.sig.page.Set(1)
		})
		ui.Watch(p.sig.selected.Get, func(id, _ int64) {
			if id == 0 {
				return
			}
			if p.ignoreSelection == id {
				p.ignoreSelection = 0
				return
			}
			st := ctrl.State()
			if st.SelectedID == id {
				return
			}
			if ctrl.Dirty() {
				p.ignoreSelection = st.SelectedID
				p.sig.selected.Set(st.SelectedID)
				p.selectEntry(id, nil)
				return
			}
			if err := ctrl.SelectEntry(id); err != nil {
				p.ignoreSelection = st.SelectedID
				p.sig.selected.Set(st.SelectedID)
			}
		})

		width := func() float32 {
			stack := c.Size().Get().Width - 248 - 56
			w := stack * 0.40
			if w < 340 {
				w = 340
			}
			if w > 440 {
				w = 440
			}
			return w
		}

		ui.DynamicOn(components.SelectedLanguage, func(string) {
			m := components.Messages()
			p.adapterOpts = p.adapterOptions(m)
			components.Page(func() {
				components.PageHeader(components.PageHeaderProps{
					Title:    m.VocabTitle(),
					Subtitle: m.VocabSummary(),
					Meta:     p.countLabel,
					MetaIcon: components.NotebookPenIcon(),
				})
				components.Row(components.Layout{
					Fill:    true,
					Grow:    true,
					GapPX:   14,
					Stretch: true,
				}, func() {
					p.listCard()
					p.editorCard(width)
				})
			})
		})
	}
}

func (p *vocabPage) apply(s vocab.State) {
	prev := p.sig.snap.Peek()
	p.sig.snap.Set(s)
	if p.sig.term.Peek() != s.Term {
		p.sig.term.Set(s.Term)
	}
	if p.sig.adapter.Peek() != s.AdapterID {
		p.sig.adapter.Set(s.AdapterID)
	}
	if p.sig.query.Peek() != s.Query {
		p.sig.query.Set(s.Query)
	}
	if p.sig.date.Peek() != s.Date {
		p.sig.date.Set(s.Date)
	}
	p.sig.entries.Set(s.Entries)
	p.sig.allEntries.Set(s.AllEntries)
	p.sig.dates.Set(s.Dates)
	if p.sig.selected.Peek() != s.SelectedID {
		p.sig.selected.Set(s.SelectedID)
	}
	key := s.Preview.Term + "\x00" + s.Preview.AudioURL
	if key != p.lastAudioKey {
		p.lastAudioKey = key
		if p.sig.audioErr.Peek() != "" {
			p.sig.audioErr.Set("")
		}
	}
	if (prev.Query != "" && s.Query == "") || (prev.Date != "" && s.Date == "") {
		if p.sig.page.Peek() != 1 {
			p.sig.page.Set(1)
		}
	}
	p.clampPage()
}

func (p *vocabPage) adapterOptions(m locales.Messages) []components.SelectOption {
	options := make([]components.SelectOption, 0, len(p.adapters))
	for _, a := range p.adapters {
		options = append(options, components.SelectOption{Value: a.ID, Label: localizedAdapterName(a.ID, a.Name, m)})
	}
	return options
}

func localizedAdapterName(id, name string, m locales.Messages) string {
	switch id {
	case "freedict-en":
		return m.DictFreeDictionary()
	case "wiktionary-zh":
		return m.DictHwxnet()
	case "qianp-zh":
		return m.DictQianp()
	}
	return name
}

func (p *vocabPage) countLabel() string {
	m := components.Messages()
	st := p.sig.snap.Get()
	total := len(p.sig.allEntries.Get())
	matched := len(p.sig.entries.Get())
	if strings.TrimSpace(st.Query) != "" || st.Date != "" {
		return m.VocabCountFiltered(matched, total)
	}
	return m.VocabCountAll(total)
}

func (p *vocabPage) selectEntry(id int64, done func()) {
	st := p.ctrl.State()
	if st.SelectedID == id && id != 0 {
		return
	}
	run := func() {
		if err := p.ctrl.SelectEntry(id); err == nil && done != nil {
			done()
		}
	}
	if p.ctrl.Dirty() {
		m := components.Messages()
		p.confirm(components.ConfirmRequest{
			Title:   m.VocabConfirmDiscardTitle(),
			Message: m.VocabDiscardSwitch(),
		}, run)
		return
	}
	run()
}

func (p *vocabPage) newDraft() {
	if !p.ctrl.Dirty() {
		p.ctrl.NewDraft()
		return
	}
	m := components.Messages()
	p.confirm(components.ConfirmRequest{
		Title:   m.VocabConfirmDiscardTitle(),
		Message: m.VocabDiscardNew(),
	}, p.ctrl.NewDraft)
}

func (p *vocabPage) save() {
	_, _ = p.ctrl.Save()
}

func (p *vocabPage) resetDraft() {
	if !p.ctrl.Dirty() {
		p.ctrl.CancelEdit()
		return
	}
	m := components.Messages()
	p.confirm(components.ConfirmRequest{
		Title:   m.VocabConfirmDiscardTitle(),
		Message: m.VocabDiscardChanges(),
	}, p.ctrl.CancelEdit)
}

func (p *vocabPage) deleteSelected() {
	if !p.ctrl.State().CanDelete {
		return
	}
	m := components.Messages()
	p.confirm(components.ConfirmRequest{
		Title:        m.VocabDeleteTitle(),
		Message:      m.VocabDeleteMessage(),
		ConfirmLabel: m.VocabDeleteConfirm(),
		Danger:       true,
	}, func() {
		_ = p.ctrl.DeleteSelected()
	})
}

func (p *vocabPage) navigationEntries() []vocab.Entry {
	visible := p.sig.entries.Get()
	selected := p.sig.selected.Get()
	for _, e := range visible {
		if e.ID == selected {
			return visible
		}
	}
	return p.sig.allEntries.Get()
}

func (p *vocabPage) selectedIndex() int {
	selected := p.sig.selected.Get()
	for i, e := range p.navigationEntries() {
		if e.ID == selected {
			return i
		}
	}
	return -1
}

func (p *vocabPage) canGoPrevious() bool {
	return p.selectedIndex() > 0
}

func (p *vocabPage) canGoNext() bool {
	items := p.navigationEntries()
	idx := p.selectedIndex()
	return idx >= 0 && idx < len(items)-1
}

func (p *vocabPage) switchEntry(offset int) {
	items := p.navigationEntries()
	idx := p.selectedIndex()
	next := idx + offset
	if idx < 0 || next < 0 || next >= len(items) {
		return
	}
	target := items[next]
	p.selectEntry(target.ID, func() {
		for i, e := range p.sig.entries.Peek() {
			if e.ID == target.ID {
				p.sig.page.Set(i/p.pageSizePeek() + 1)
				return
			}
		}
	})
}
