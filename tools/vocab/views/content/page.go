package content

import (
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/vocab/controller"
	"my-tools/tools/vocab/locales"
)

type vocabSignals struct {
	snap     *ui.Signal[controller.State]
	term     *ui.Signal[string]
	adapter  *ui.Signal[string]
	query    *ui.Signal[string]
	date     *ui.Signal[string]
	entries  *ui.Signal[[]controller.EntrySummary]
	dates    *ui.Signal[[]string]
	selected *ui.Signal[int64]
	page     *ui.Signal[int]
	pageSize *ui.Signal[string]
	audioErr *ui.Signal[string]
}

type vocabPage struct {
	ctrl    *controller.Controller
	host    tool.Host
	confirm tool.ConfirmHandler
	audio   tool.AudioPlayer
	post    func(func())

	sig vocabSignals

	lastAudioKey    string
	ignoreSelection int64
}

func newVocabSignals(initial controller.State) vocabSignals {
	return vocabSignals{
		snap:     ui.NewSignalFunc(initial, nil),
		term:     ui.NewSignal(initial.Term),
		adapter:  ui.NewSignal(initial.AdapterID),
		query:    ui.NewSignal(initial.Query),
		date:     ui.NewSignal(initial.Date),
		entries:  ui.NewSignalFunc(initial.Entries, nil),
		dates:    ui.NewSignalFunc(initial.Dates, nil),
		selected: ui.NewSignal(initial.SelectedID),
		page:     ui.NewSignal(max(initial.Page, 1)),
		pageSize: ui.NewSignal(strconv.Itoa(defaultPageSize(initial.PageSize))),
		audioErr: ui.NewSignal(""),
	}
}

func newVocabPage(ctrl *controller.Controller, host tool.Host, initial controller.State) *vocabPage {
	var confirm tool.ConfirmHandler
	var audio tool.AudioPlayer
	if host != nil {
		confirm = host.Confirm
		audio = host.Audio()
	}
	if confirm == nil {
		confirm = func(_ tool.ConfirmRequest, onConfirm func()) {
			if onConfirm != nil {
				onConfirm()
			}
		}
	}
	p := &vocabPage{
		ctrl:    ctrl,
		host:    host,
		confirm: confirm,
		audio:   audio,
		sig:     newVocabSignals(initial),
	}
	return p
}

// Vocab builds the vocabulary page for a controller. The host supplies dialogs
// and playback so tests can stub them.
func Vocab(ctrl *controller.Controller, host tool.Host) func() {
	return func() {
		c := ui.Current()
		initial := ctrl.State()
		p := newVocabPage(ctrl, host, initial)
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
		})
		ui.Watch(p.sig.adapter.Get, func(value, _ string) {
			if ctrl.State().AdapterID == value {
				return
			}
			ctrl.SetAdapter(value)
		})
		ui.Watch(p.sig.page.Get, func(page, _ int) {
			if ctrl.State().Page == page {
				return
			}
			ctrl.SetPage(page)
		})
		ui.Watch(p.sig.pageSize.Get, func(raw, _ string) {
			size := parsePageSize(raw)
			if ctrl.State().PageSize == size {
				return
			}
			ctrl.SetPageSize(size)
			p.persistPageSize(size)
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
			m := toolMessages()
			components.Page(func() {
				components.PageHeader(components.PageHeaderProps{
					Title:    m.VocabTitle(),
					Subtitle: m.VocabSummary(),
					Actions: func() {
						components.Button(components.ButtonProps{
							Label:   m.VocabSettingsButton(),
							Icon:    components.SettingsIcon(),
							Variant: components.ButtonSecondary,
							OnClick: func() {
								if p.host != nil {
									p.host.OpenSettings("vocab")
								}
							},
						})
					},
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

func (p *vocabPage) apply(s controller.State) {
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
	p.sig.dates.Set(s.Dates)
	if s.Page > 0 && p.sig.page.Peek() != s.Page {
		p.sig.page.Set(s.Page)
	}
	if raw := strconv.Itoa(s.PageSize); s.PageSize > 0 && p.sig.pageSize.Peek() != raw {
		p.sig.pageSize.Set(raw)
	}
	if p.sig.selected.Peek() != s.SelectedID {
		p.sig.selected.Set(s.SelectedID)
	}
	key := s.Preview.Term + "\x00" + s.Preview.Phonetic
	if key != p.lastAudioKey {
		p.lastAudioKey = key
		if p.sig.audioErr.Peek() != "" {
			p.sig.audioErr.Set("")
		}
	}
}

func (p *vocabPage) adapterOptions(adapters []controller.AdapterOption, m locales.Messages) []components.SelectOption {
	options := make([]components.SelectOption, 0, len(adapters))
	for _, a := range adapters {
		options = append(options, components.SelectOption{Value: a.ID, Label: localizedAdapterName(a.ID, a.Name, m)})
	}
	return options
}

func localizedAdapterName(id, name string, m locales.Messages) string {
	switch id {
	case "cambridge-en-zh":
		return m.DictCambridge()
	case "wiktionary-zh":
		return m.DictHwxnet()
	}
	return name
}

func (p *vocabPage) countLabel() string {
	m := toolMessages()
	st := p.sig.snap.Get()
	total := st.Total
	matched := st.Matched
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
		m := toolMessages()
		p.confirm(tool.ConfirmRequest{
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
	m := toolMessages()
	p.confirm(tool.ConfirmRequest{
		Title:   m.VocabConfirmDiscardTitle(),
		Message: m.VocabDiscardNew(),
	}, p.ctrl.NewDraft)
}

func (p *vocabPage) save() {
	_, _ = p.ctrl.Save()
}

func (p *vocabPage) resetDraft() {
	p.ctrl.CancelEdit()
}

func (p *vocabPage) deleteSelected() {
	if !p.ctrl.State().CanDelete {
		return
	}
	m := toolMessages()
	p.confirm(tool.ConfirmRequest{
		Title:        m.VocabDeleteTitle(),
		Message:      m.VocabDeleteMessage(),
		ConfirmLabel: m.VocabDeleteConfirm(),
		Danger:       true,
	}, func() {
		_ = p.ctrl.DeleteSelected()
	})
}

func (p *vocabPage) canGoPrevious() bool {
	return p.sig.snap.Get().PreviousID != 0
}

func (p *vocabPage) canGoNext() bool {
	return p.sig.snap.Get().NextID != 0
}

func (p *vocabPage) switchEntry(offset int) {
	st := p.sig.snap.Get()
	target := st.NextID
	if offset < 0 {
		target = st.PreviousID
	}
	if target == 0 {
		return
	}
	p.selectEntry(target, func() { p.ctrl.RevealEntry(target) })
}

func defaultPageSize(size int) int {
	if size <= 0 {
		return 10
	}
	return size
}
