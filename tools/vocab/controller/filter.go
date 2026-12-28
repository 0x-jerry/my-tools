package controller

import (
	"sort"
	"time"
)

const dateKeyLayout = "2006-01-02"

func dateKey(t time.Time) string {
	return t.Local().Format(dateKeyLayout)
}

func validDateKey(raw string) bool {
	if len(raw) != len(dateKeyLayout) {
		return false
	}
	t, err := time.ParseInLocation(dateKeyLayout, raw, time.Local)
	return err == nil && t.Format(dateKeyLayout) == raw
}

func filterEntries(entries []Entry, date string) []Entry {
	if date == "" {
		return entries
	}
	out := make([]Entry, 0, len(entries))
	for _, e := range entries {
		if dateKey(e.CreatedAt) == date {
			out = append(out, e)
		}
	}
	return out
}

func collectDates(entries []Entry) []string {
	seen := make(map[string]bool, len(entries))
	dates := make([]string, 0, len(entries))
	for _, e := range entries {
		key := dateKey(e.CreatedAt)
		if !seen[key] {
			seen[key] = true
			dates = append(dates, key)
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(dates)))
	return dates
}
