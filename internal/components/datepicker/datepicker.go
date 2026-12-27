package datepicker

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/button"
	"my-tools/internal/components/icons"
	"my-tools/internal/components/language"
	"my-tools/internal/components/theme"
)

// DatePickerProps describes a local-date filter with a calendar popover.
type DatePickerProps struct {
	Value       *ui.Signal[string]
	Dates       func() []string
	Label       string
	Placeholder string
}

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

// DatePicker renders the date filter control and its calendar popover.
func DatePicker(p DatePickerProps) ui.Element {
	label := p.Label
	if label == "" {
		label = language.M().DateFilterLabel()
	}
	placeholder := p.Placeholder
	if placeholder == "" {
		placeholder = language.M().DateFilterPlaceholder()
	}
	now := time.Now()
	todayKey := localDateKey(now.Year(), now.Month(), now.Day())
	open := ui.NewSignal(false)
	viewYear := ui.NewSignal(now.Year())
	viewMonth := ui.NewSignal(int(now.Month()))
	clearVisible := func() bool {
		return p.Value.Get() != "" && !open.Get()
	}
	syncView := func() {
		base, ok := parseDateKey(p.Value.Peek())
		if !ok {
			base = time.Now()
		}
		viewYear.Set(base.Year())
		viewMonth.Set(int(base.Month()))
	}
	selectDate := func(date string) {
		p.Value.Set(date)
		open.Set(false)
	}
	clearDate := func() {
		p.Value.Set("")
		open.Set(false)
	}

	wrapper := ui.Box().Style(style.Of(
		style.Position(style.Relative),
		style.Height(theme.ControlHeight),
		style.Align(style.Start),
	))
	var trigger ui.Element
	wrapper.Children(func() {
		trigger = ui.Button("").Label(label).Style(style.Of(
			style.Height(theme.ControlHeight),
			style.PaddingLeft(9),
			style.PaddingRight(9),
			style.Gap(6),
			style.Align(style.Center),
			style.Background(style.Palette.Surface),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Radius(5),
			style.TextColor(style.Palette.TextMuted),
			style.FontSize(theme.TextSize(11.5)),
			style.FontWeight(style.Medium),
			style.Cursor(style.CursorPointer),
			style.Hover(style.BorderColor(style.Palette.BorderStrong), style.TextColor(style.Palette.Text)),
			style.When(open.Get,
				style.BorderColor(theme.AccentBorder()),
				style.TextColor(style.Palette.Accent),
				style.Background(style.Palette.Surface),
			),
		))
		trigger.OnClick(func() {
			if open.Peek() {
				open.Set(false)
				return
			}
			syncView()
			open.Set(true)
		})
		trigger.Children(func() {
			color := func() style.Color {
				if open.Get() {
					return style.Palette.Accent
				}
				if p.Value.Get() != "" {
					return style.Palette.Text
				}
				return style.Palette.TextMuted
			}
			ui.Icon(icons.Calendar).Style(style.Of(
				style.Width(14),
				style.Height(14),
				style.TextColor(color),
			))
			ui.Text(func() string {
				if v := p.Value.Get(); v != "" {
					return v
				}
				return placeholder
			}).Style(style.Of(
				style.FontSize(theme.TextSize(11.5)),
				style.FontWeight(style.Medium),
				style.NoWrap(true),
				style.TextColor(color),
			))
			ui.Icon(icons.ChevronDown).Style(style.Of(
				style.Width(11),
				style.Height(11),
				style.TextColor(color),
				style.When(clearVisible, style.Opacity(0)),
			))
		})
		ui.Show(clearVisible, func() {
			clearBtn := ui.ButtonBase().Label(language.M().DateClearLabel()).Style(style.Of(
				style.Position(style.Absolute),
				style.Top(6),
				style.Right(6),
				style.Width(18),
				style.Height(18),
				style.Radius(4),
				style.Align(style.Center),
				style.Justify(style.Center),
				style.Background(style.Transparent),
				style.TextColor(style.Palette.TextMuted),
				style.BorderWidth(0),
				style.Cursor(style.CursorPointer),
				style.Hover(style.Background(style.Palette.SurfaceHover), style.TextColor(style.Palette.Text)),
			))
			clearBtn.OnClick(clearDate)
			clearBtn.Children(func() {
				ui.Icon(icons.X).Style(style.Of(style.Width(11), style.Height(11)))
			})
		})
	})

	cells := ui.NewMemoFunc(func() []calendarDay {
		year := viewYear.Get()
		month := time.Month(viewMonth.Get())
		marked := map[string]bool{}
		if p.Dates != nil {
			for _, d := range p.Dates() {
				marked[d] = true
			}
		}
		first := time.Date(year, month, 1, 12, 0, 0, 0, time.Local)
		offset := (int(first.Weekday()) + 6) % 7
		next := first.AddDate(0, 1, 0)
		days := next.AddDate(0, 0, -1).Day()
		out := make([]calendarDay, 0, offset+days)
		for i := 0; i < offset; i++ {
			out = append(out, calendarDay{key: fmt.Sprintf("blank-%d", i), blank: true})
		}
		for d := 1; d <= days; d++ {
			date := localDateKey(year, month, d)
			out = append(out, calendarDay{key: date, date: date, day: d, marked: marked[date]})
		}
		return out
	}, func(a, b []calendarDay) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})

	ui.Popover(trigger, open, func(panel ui.Element) {
		panel.Style(style.Of(
			style.Width(268),
			style.Padding(10),
			style.Background(style.Palette.Surface),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Radius(8),
			style.Gap(0),
			style.Shadow(
				style.BoxShadow{Y: 1, Blur: 2, Color: style.RGBA(15, 23, 42, 0.07)},
				style.BoxShadow{Y: 4, Blur: 12, Color: style.RGBA(15, 23, 42, 0.16)},
			),
		))
		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Justify(style.SpaceBetween),
			style.Gap(8),
		)).Children(func() {
			button.IconButton(button.IconButtonProps{
				Label: language.M().DatePrevMonth(),
				Icon:  icons.ChevronLeft,
				Size:  26,
				OnClick: func() {
					first := time.Date(viewYear.Peek(), time.Month(viewMonth.Peek())-1, 1, 12, 0, 0, 0, time.Local)
					viewYear.Set(first.Year())
					viewMonth.Set(int(first.Month()))
				},
			})
			ui.Text(func() string {
				return language.M().DateMonthTitle(fmt.Sprintf("%d", viewYear.Get()), fmt.Sprintf("%d", viewMonth.Get()))
			}).Style(style.Of(
				style.FontSize(theme.TextSize(12)),
				style.TextColor(style.Palette.Text),
			))
			button.IconButton(button.IconButtonProps{
				Label: language.M().DateNextMonth(),
				Icon:  icons.ChevronRight,
				Size:  26,
				OnClick: func() {
					first := time.Date(viewYear.Peek(), time.Month(viewMonth.Peek())+1, 1, 12, 0, 0, 0, time.Local)
					viewYear.Set(first.Year())
					viewMonth.Set(int(first.Month()))
				},
			})
		})
		weekdays := []string{
			language.M().DateWeekdayMon(),
			language.M().DateWeekdayTue(),
			language.M().DateWeekdayWed(),
			language.M().DateWeekdayThu(),
			language.M().DateWeekdayFri(),
			language.M().DateWeekdaySat(),
			language.M().DateWeekdaySun(),
		}
		ui.Box().Style(style.Of(
			style.Width(style.Fill),
			style.Columns(style.Repeat(7, style.Fr(1))),
			style.Gap(4),
			style.MarginTop(8),
			style.Height(24),
		)).Children(func() {
			for _, w := range weekdays {
				w := w
				ui.Text(w).Style(style.Of(
					style.Height(24),
					style.LineHeight(24.0/10),
					style.FontSize(theme.TextSize(10)),
					style.TextAlign(style.Center),
					style.TextColor(theme.TextSubtle()),
				))
			}
		})
		grid := ui.Box().Style(style.Of(
			style.Width(style.Fill),
			style.Columns(style.Repeat(7, style.Fr(1))),
			style.Gap(4),
		))
		grid.Children(func() {
			ui.For(cells, func(c calendarDay) string { return c.key }, func(c calendarDay) {
				if c.blank {
					ui.Box().Style(style.Of(style.Width(style.Fill), style.AspectRatio(1)))
					return
				}
				cell := c
				selected := func() bool { return p.Value.Get() == cell.date }
				isToday := cell.date == todayKey
				label := cell.date
				if cell.marked {
					label = language.M().DateMarked(label)
				}
				btn := ui.ButtonBase().Label(label).Style(style.Of(
					style.Width(style.Fill),
					style.AspectRatio(1),
					style.Radius(6),
					style.BorderWidth(1),
					style.BorderColor(style.Transparent),
					style.Background(style.Transparent),
					style.Align(style.Center),
					style.Justify(style.Center),
					style.Cursor(style.CursorPointer),
					style.When(selected,
						style.Background(style.Palette.Accent),
						style.BorderColor(style.Palette.Accent),
						style.Hover(
							style.Background(style.Palette.AccentHover),
							style.BorderColor(style.Palette.AccentHover),
						),
					),
					style.When(func() bool { return !selected() },
						style.Hover(style.Background(style.Palette.SurfaceHover)),
					),
					style.When(func() bool { return isToday && !selected() },
						style.BorderColor(style.Palette.BorderStrong),
					),
				))
				btn.OnClick(func() { selectDate(cell.date) })
				btn.Children(func() {
					ui.Box().Style(style.Of(
						style.Position(style.Relative),
						style.Width(style.Fill),
						style.Height(style.Fill),
						style.Align(style.Center),
						style.Justify(style.Center),
					)).Children(func() {
						ui.Text(fmt.Sprintf("%d", cell.day)).Style(style.Of(
							style.FontSize(theme.TextSize(12)),
							style.LineHeight(1),
							style.TextColor(style.Palette.Text),
							style.When(selected,
								style.TextColor(style.Palette.AccentText),
							),
						))
						if cell.marked {
							ui.Box().Style(style.Of(
								style.Position(style.Absolute),
								style.Left(0),
								style.Right(0),
								style.Bottom(4),
								style.Height(4),
								style.Align(style.Center),
								style.Justify(style.Center),
							)).Children(func() {
								ui.Box().Style(style.Of(
									style.Width(4),
									style.Height(4),
									style.Radius(999),
									style.Background(style.Palette.Accent),
									style.When(selected, style.Background(style.Palette.AccentText)),
								))
							})
						}
					})
				})
			})
		})
		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.MarginTop(8),
			style.PaddingTop(8),
			style.BorderWidth(1, 0, 0, 0),
			style.BorderColor(theme.BorderSoft()),
			style.Justify(style.SpaceBetween),
			style.Align(style.Center),
		)).Children(func() {
			footerAction := func(label, text string, primary bool, disabled func() bool, onClick func()) {
				el := ui.ButtonBase().Label(label).Style(style.Of(
					style.PaddingX(4),
					style.PaddingY(2),
					style.Radius(4),
					style.Background(style.Transparent),
					style.BorderWidth(0),
					style.FontSize(theme.TextSize(11.5)),
					style.Cursor(style.CursorPointer),
					style.TextColor(style.Palette.TextMuted),
					style.Hover(style.TextColor(style.Palette.Text)),
					style.Disabled(style.Opacity(0.45), style.Cursor(style.CursorDefault)),
				))
				if primary {
					el = el.Style(style.Of(
						style.TextColor(style.Palette.Accent),
						style.Hover(style.TextColor(style.Palette.AccentHover)),
					))
				}
				if disabled != nil {
					el = el.Disabled(disabled)
				}
				el.OnClick(onClick)
				el.Children(func() {
					ui.Text(text).Style(style.Of(
						style.FontSize(theme.TextSize(11.5)),
						style.TextColor(func() style.Color {
							if primary {
								return style.Palette.Accent
							}
							return style.Palette.TextMuted
						}),
					))
				})
			}
			footerAction(language.M().DateFooterClearLabel(), language.M().DateClearLabel(), false, func() bool { return p.Value.Get() == "" }, clearDate)
			footerAction(language.M().DateToday(), language.M().DateToday(), true, nil, func() { selectDate(todayKey) })
		})
	}, ui.Placement{Side: ui.SideBottom, Align: style.End, Offset: 6})

	return wrapper
}
