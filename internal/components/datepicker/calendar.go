package datepicker

import "time"

type calendarDay struct {
	key    string
	date   string
	day    int
	marked bool
	blank  bool
}

func localDateKey(year int, month time.Month, day int) string {
	return time.Date(year, month, day, 12, 0, 0, 0, time.Local).Format("2006-01-02")
}

func parseDateKey(raw string) (time.Time, bool) {
	if raw == "" {
		return time.Time{}, false
	}
	t, err := time.ParseInLocation("2006-01-02", raw, time.Local)
	return t, err == nil
}
