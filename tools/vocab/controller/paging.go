package controller

import (
	"strings"

	"my-tools/tools/vocab/locales"
)

// SetPage changes the current list page and reloads its rows.
func (c *Controller) SetPage(page int) {
	c.mu.Lock()
	if page < 1 {
		page = 1
	}
	c.page = page
	c.reloadEntriesLocked()
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
}

// SetPageSize changes the page size, resets to page 1, and reloads rows.
func (c *Controller) SetPageSize(size int) {
	if size <= 0 {
		return
	}
	c.mu.Lock()
	c.pageSize = size
	c.page = 1
	c.reloadEntriesLocked()
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
}

// RevealEntry switches to the page containing id when it is in the current filter.
func (c *Controller) RevealEntry(id int64) {
	c.mu.Lock()
	page, err := c.store.PageOf(c.ctx, c.state.Query, c.state.Date, id, c.pageSize)
	if err != nil || page <= 0 || page == c.page {
		c.mu.Unlock()
		return
	}
	c.page = page
	changed := c.reloadEntriesLocked()
	c.refreshDerivedLocked()
	c.mu.Unlock()
	if changed {
		c.fire()
	}
}

// SetDate filters entries by their local creation date, or clears the filter
// when date is empty.
func (c *Controller) SetDate(date string) {
	if date != "" && !validDateKey(date) {
		return
	}
	c.mu.Lock()
	c.state.Date = date
	c.page = 1
	c.reloadEntriesLocked()
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
}

func (c *Controller) reloadEntriesLocked() bool {
	if err := c.loadListLocked(); err != nil {
		c.state.Message = locales.VocabLoadFailed(err.Error())
		return false
	}
	c.refreshNeighborsLocked()
	return true
}

func (c *Controller) loadListLocked() error {
	total, err := c.store.Count(c.ctx, "", "")
	if err != nil {
		return err
	}
	matched := total
	if strings.TrimSpace(c.state.Query) != "" || c.state.Date != "" {
		matched, err = c.store.Count(c.ctx, c.state.Query, c.state.Date)
		if err != nil {
			return err
		}
	}
	dates, err := c.store.Dates(c.ctx)
	if err != nil {
		return err
	}
	if c.pageSize <= 0 {
		c.pageSize = defaultPageSize
	}
	pages := max((matched+c.pageSize-1)/c.pageSize, 1)
	if c.page < 1 {
		c.page = 1
	}
	if c.page > pages {
		c.page = pages
	}
	entries, err := c.store.ListPage(c.ctx, c.state.Query, c.state.Date, (c.page-1)*c.pageSize, c.pageSize)
	if err != nil {
		return err
	}
	c.state.Total = total
	c.state.Matched = matched
	c.state.Page = c.page
	c.state.PageSize = c.pageSize
	c.state.Entries = entries
	c.state.Dates = dates
	return nil
}

func (c *Controller) refreshNeighborsLocked() {
	c.state.PreviousID = 0
	c.state.NextID = 0
	id := c.state.SelectedID
	if id == 0 {
		return
	}
	if prev, ok, err := c.store.Neighbor(c.ctx, c.state.Query, c.state.Date, id, false); err == nil && ok {
		c.state.PreviousID = prev
	}
	if next, ok, err := c.store.Neighbor(c.ctx, c.state.Query, c.state.Date, id, true); err == nil && ok {
		c.state.NextID = next
	}
}
