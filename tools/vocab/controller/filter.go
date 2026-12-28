package controller

import "time"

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
