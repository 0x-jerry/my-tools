package content

import (
	"encoding/json"
	"strconv"

	"my-tools/tools/vocab/controller"
)

func parsePageSize(raw string) int {
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 10
	}
	return n
}

func (p *vocabPage) persistPageSize(size int) {
	if p.host == nil {
		return
	}
	settingsCtrl := p.host.Settings()
	if settingsCtrl == nil {
		return
	}
	settings, err := controller.ParseSettings(settingsCtrl.ToolSettings("vocab"))
	if err != nil {
		settings = controller.DefaultSettings()
	}
	if settings.PageSize == size {
		return
	}
	settings.PageSize = size
	raw, err := json.Marshal(settings)
	if err != nil {
		return
	}
	_ = settingsCtrl.SetToolSettings("vocab", raw, controller.SettingsModel{}.Normalize)
}

func (p *vocabPage) totalPages() int {
	st := p.sig.snap.Get()
	return pageCount(st.Matched, st.PageSize)
}

func (p *vocabPage) totalPagesPeek() int {
	st := p.sig.snap.Peek()
	return pageCount(st.Matched, st.PageSize)
}

func pageCount(total, size int) int {
	if size <= 0 {
		size = 10
	}
	pages := (total + size - 1) / size
	if pages < 1 {
		return 1
	}
	return pages
}

func (p *vocabPage) pageSummary() string {
	m := toolMessages()
	st := p.sig.snap.Get()
	if st.Matched == 0 {
		return m.VocabPageSummaryEmpty()
	}
	size := st.PageSize
	if size <= 0 {
		size = 10
	}
	page := max(st.Page, 1)
	start := (page-1)*size + 1
	end := min(start+size-1, st.Matched)
	return m.VocabPageSummary(start, end, st.Matched)
}
