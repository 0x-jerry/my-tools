package vocab

import (
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab"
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
	confirm func(string, string) bool
	audio   tool.AudioPlayer
	post    func(func())

	sig vocabSignals

	adapterOpts  []components.SelectOption
	lastAudioKey string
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

func newVocabPage(ctrl *vocab.Controller, confirm func(string, string) bool, audio tool.AudioPlayer, initial vocab.State) *vocabPage {
	if confirm == nil {
		confirm = func(string, string) bool { return true }
	}
	p := &vocabPage{
		ctrl:    ctrl,
		confirm: confirm,
		audio:   audio,
		sig:     newVocabSignals(initial),
	}
	for _, a := range initial.Adapters {
		p.adapterOpts = append(p.adapterOpts, components.SelectOption{Value: a.ID, Label: a.Name})
	}
	p.sig.paged = ui.NewMemoFunc(p.slicePage, pageEqual)
	return p
}

// Vocab builds the vocabulary page for a controller. confirm and audio are
// supplied by the shell so tests can stub dialogs and playback.
func Vocab(ctrl *vocab.Controller, confirm func(title, message string) bool, audio tool.AudioPlayer) func() {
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
			st := ctrl.State()
			if st.SelectedID == id {
				return
			}
			if !p.selectEntry(id) && p.sig.selected.Peek() != st.SelectedID {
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

		components.Page(func() {
			components.PageHeader(components.PageHeaderProps{
				Title:    "生词本",
				Subtitle: "输入单词或生僻字，查询读音、释义和例句，确认后保存到本机。",
				Meta:     p.countLabel,
				MetaIcon: components.BookIcon(),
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

func parsePageSize(raw string) int {
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 10
	}
	return n
}

func (p *vocabPage) pageSizeValue() int {
	return parsePageSize(p.sig.pageSize.Get())
}

func (p *vocabPage) pageSizePeek() int {
	return parsePageSize(p.sig.pageSize.Peek())
}

func pageCount(total, size int) int {
	pages := (total + size - 1) / size
	if pages < 1 {
		return 1
	}
	return pages
}

func (p *vocabPage) totalPages() int {
	return pageCount(len(p.sig.entries.Get()), p.pageSizeValue())
}

func (p *vocabPage) totalPagesPeek() int {
	return pageCount(len(p.sig.entries.Peek()), p.pageSizePeek())
}

func (p *vocabPage) currentPage() int {
	page := p.sig.page.Get()
	if page < 1 {
		return 1
	}
	if max := p.totalPages(); page > max {
		return max
	}
	return page
}

func (p *vocabPage) clampPage() {
	page := p.sig.page.Peek()
	if page < 1 {
		page = 1
	}
	if max := p.totalPagesPeek(); page > max {
		page = max
	}
	if page != p.sig.page.Peek() {
		p.sig.page.Set(page)
	}
}

func (p *vocabPage) slicePage() []vocab.Entry {
	items := p.sig.entries.Get()
	size := p.pageSizeValue()
	page := p.currentPage()
	start := (page - 1) * size
	if start >= len(items) {
		return nil
	}
	end := start + size
	if end > len(items) {
		end = len(items)
	}
	return items[start:end]
}

func pageEqual(a, b []vocab.Entry) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].Term != b[i].Term ||
			a[i].Phonetic != b[i].Phonetic || !a[i].UpdatedAt.Equal(b[i].UpdatedAt) {
			return false
		}
	}
	return true
}

func (p *vocabPage) pageSummary() string {
	total := len(p.sig.entries.Get())
	if total == 0 {
		return "共 0 条"
	}
	size := p.pageSizeValue()
	start := (p.currentPage()-1)*size + 1
	end := start + size - 1
	if end > total {
		end = total
	}
	return fmt.Sprintf("第 %d-%d 条，共 %d 条", start, end, total)
}

func (p *vocabPage) countLabel() string {
	st := p.sig.snap.Get()
	total := len(p.sig.allEntries.Get())
	matched := len(p.sig.entries.Get())
	if strings.TrimSpace(st.Query) != "" || st.Date != "" {
		return fmt.Sprintf("%d / %d 条词条", matched, total)
	}
	return fmt.Sprintf("%d 条词条", total)
}

func (p *vocabPage) selectEntry(id int64) bool {
	st := p.ctrl.State()
	if st.SelectedID == id && id != 0 {
		return true
	}
	if p.ctrl.Dirty() && !p.confirm("放弃未保存的修改", "当前修改尚未保存，确定切换词条吗？") {
		return false
	}
	if err := p.ctrl.SelectEntry(id); err != nil {
		return false
	}
	return true
}

func (p *vocabPage) newDraft() {
	if p.ctrl.Dirty() && !p.confirm("放弃未保存的修改", "当前修改尚未保存，确定新增词条吗？") {
		return
	}
	p.ctrl.NewDraft()
}

func (p *vocabPage) save() {
	_, _ = p.ctrl.Save()
}

func (p *vocabPage) resetDraft() {
	if p.ctrl.Dirty() && !p.confirm("放弃未保存的修改", "确定放弃当前修改吗？") {
		return
	}
	p.ctrl.CancelEdit()
}

func (p *vocabPage) deleteSelected() {
	if !p.ctrl.State().CanDelete {
		return
	}
	if !p.confirm("删除词条", "确定删除这条词条吗？删除后无法恢复。") {
		return
	}
	_ = p.ctrl.DeleteSelected()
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
	if !p.selectEntry(target.ID) {
		return
	}
	for i, e := range p.sig.entries.Get() {
		if e.ID == target.ID {
			p.sig.page.Set(i/p.pageSizePeek() + 1)
			return
		}
	}
}
