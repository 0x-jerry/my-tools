package pagination

import (
	"slices"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/button"
	"my-tools/internal/components/icons"
	"my-tools/internal/components/language"
	"my-tools/internal/components/select"
	"my-tools/internal/components/theme"
)

// PaginationProps describes the vocabulary list footer.
type PaginationProps struct {
	Page       *ui.Signal[int]
	PageSize   *ui.Signal[string]
	TotalPages func() int
	Summary    func() string
	OnPage     func(int)
}

// Pagination renders summary, page-size selector and page controls.
func Pagination(p PaginationProps) ui.Element {
	footer := ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.PaddingTop(10),
		style.MarginTop(10),
		style.BorderWidth(1, 0, 0, 0),
		style.BorderColor(theme.BorderSoft()),
		style.Align(style.Center),
		style.Justify(style.SpaceBetween),
		style.GapX(12),
		style.GapY(8),
		style.Wrap(true),
	))
	footer.Children(func() {
		ui.Row().Style(style.Of(
			style.Gap(10),
			style.Align(style.Center),
		)).Children(func() {
			ui.Text(p.Summary).Style(style.Of(
				style.FontSize(theme.TextSize(11)),
				style.TextColor(style.Palette.TextMuted),
				style.NoWrap(true),
			))
			ui.Row().Style(style.Of(
				style.Gap(6),
				style.Align(style.Center),
			)).Children(func() {
				ui.Text(language.M().PaginationPerPage()).Style(style.Of(
					style.FontSize(theme.TextSize(11)),
					style.TextColor(style.Palette.TextMuted),
					style.NoWrap(true),
				))
				ui.Box().Style(style.Of(style.Width(78))).Children(func() {
					selectbox.Select(selectbox.SelectProps{
						Value:     p.PageSize,
						Label:     language.M().PaginationPageSizeLabel(),
						Compact:   true,
						Top:       true,
						FillWidth: true,
						Options: []selectbox.SelectOption{
							{Value: "10", Label: language.M().PaginationPageSizeOption(10)},
							{Value: "20", Label: language.M().PaginationPageSizeOption(20)},
							{Value: "50", Label: language.M().PaginationPageSizeOption(50)},
						},
					})
				})
			})
		})
		ui.Row().Style(style.Of(
			style.Gap(4),
			style.Align(style.Center),
		)).Children(func() {
			button.IconButton(button.IconButtonProps{
				Label:    language.M().PaginationPrevious(),
				Icon:     icons.ChevronLeft,
				Size:     26,
				Disabled: func() bool { return p.Page.Get() <= 1 },
				OnClick:  func() { p.OnPage(p.Page.Peek() - 1) },
			})
			paginated := ui.NewMemoFunc(func() []int {
				return pageItems(max(p.TotalPages(), 1), p.Page.Get())
			}, slices.Equal)
			ui.For(paginated, func(n int) int { return n }, func(n int) {
				if n < 0 {
					ui.Text("…").Style(style.Of(
						style.MinWidth(20),
						style.Align(style.Center),
						style.FontSize(theme.TextSize(11.5)),
						style.TextColor(style.Palette.TextMuted),
					))
					return
				}
				selected := func() bool { return p.Page.Get() == n }
				btn := ui.ButtonBase().Label(language.M().PaginationPage(n)).Style(style.Of(
					style.MinWidth(26),
					style.Height(26),
					style.PaddingX(6),
					style.Radius(5),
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
						style.Hover(style.Background(style.Palette.Accent.Alpha(0.10))),
					),
				))
				btn.OnClick(func() { p.OnPage(n) })
				btn.Children(func() {
					ui.Text(strconv.Itoa(n)).Style(style.Of(
						style.FontSize(theme.TextSize(11.5)),
						style.TextColor(func() style.Color {
							if selected() {
								return style.Palette.AccentText
							}
							return style.Palette.TextMuted
						}),
					))
				})
			})
			button.IconButton(button.IconButtonProps{
				Label: language.M().PaginationNext(),
				Icon:  icons.ChevronRight,
				Size:  26,
				Disabled: func() bool {
					total := max(p.TotalPages(), 1)
					return p.Page.Get() >= total
				},
				OnClick: func() { p.OnPage(p.Page.Peek() + 1) },
			})
		})
	})
	return footer
}

func pageItems(total, current int) []int {
	if total < 1 {
		total = 1
	}
	if current < 1 {
		current = 1
	}
	if current > total {
		current = total
	}
	if total <= 7 {
		out := make([]int, total)
		for i := range out {
			out[i] = i + 1
		}
		return out
	}
	wanted := map[int]bool{1: true, total: true}
	for page := current - 1; page <= current+1; page++ {
		if page >= 1 && page <= total {
			wanted[page] = true
		}
	}
	out := make([]int, 0, 7)
	prev := 0
	for page := 1; page <= total; page++ {
		if !wanted[page] {
			continue
		}
		if prev > 0 && page > prev+1 {
			out = append(out, -(prev + 1))
		}
		out = append(out, page)
		prev = page
	}
	return out
}
