package vocab

import (
	"strconv"

	"my-tools/internal/components"
	"my-tools/internal/tools/vocab"
)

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
	m := components.Messages()
	total := len(p.sig.entries.Get())
	if total == 0 {
		return m.VocabPageSummaryEmpty()
	}
	size := p.pageSizeValue()
	start := (p.currentPage()-1)*size + 1
	end := start + size - 1
	if end > total {
		end = total
	}
	return m.VocabPageSummary(start, end, total)
}
