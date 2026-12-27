package list

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/empty"
	"my-tools/internal/components/language"
	"my-tools/internal/components/theme"
)

// ListProps describes a virtualized list bound to an item signal.
type ListProps[T any, K comparable] struct {
	Items      func() []T
	Key        func(T) K
	Selected   *ui.Signal[K]
	Row        func(T, ui.ListRow)
	RowLabel   func(T) string
	OnActivate func(T)
	Label      string
	EmptyGlyph string
	EmptyTitle string
	EmptyText  string
}

// List wraps MyGo's virtualized list with app styling.
func List[T any, K comparable](p ListProps[T, K]) ui.Element {
	fallback := p.EmptyText
	if fallback == "" {
		fallback = language.M().ListEmpty()
	}
	root := ui.Box().Style(style.Of(
		style.Width(style.Fill),
		style.Grow(1),
		style.MinHeight(0),
	))
	root.Children(func() {
		ui.Show(func() bool { return len(p.Items()) == 0 }, func() {
			if p.EmptyGlyph == "" && p.EmptyTitle == "" {
				ui.Column().Style(style.Of(
					style.Width(style.Fill),
					style.Height(style.Fill),
					style.Grow(1),
					style.Align(style.Center),
					style.Justify(style.Center),
					style.Padding(12),
				)).Children(func() {
					ui.Text(fallback).Style(style.Of(
						style.FontSize(theme.TextSize(12)),
						style.TextColor(style.Palette.TextMuted),
						style.TextAlign(style.Center),
					))
				})
				return
			}
			empty.EmptyState(empty.EmptyStateProps{
				Glyph:   p.EmptyGlyph,
				Title:   p.EmptyTitle,
				Message: fallback,
			})
		}, func() {
			rowStyle := style.Of(
				style.Padding(4, 0),
				style.BorderWidth(0),
				style.Background(style.Transparent),
				style.Hover(style.Background(style.Transparent)),
			)
			el := ui.List(p.Items, p.Key, func(item T, r ui.ListRow) {
				if p.Row != nil {
					p.Row(item, r)
				}
			})
			el.RowHeight(44)
			el.RowStyle(rowStyle)
			el.SelectionColor(style.Transparent)
			el.SelectionTextColor(style.Palette.Text)
			if p.Selected != nil {
				el.Select(p.Selected)
			}
			if p.OnActivate != nil {
				el.OnActivate(p.OnActivate)
			}
			if p.RowLabel != nil {
				el.RowLabel(p.RowLabel)
			}
			if p.Label != "" {
				el.Label(p.Label)
			}
			el.Style(style.Of(
				style.Width(style.Fill),
				style.Height(style.Fill),
				style.Grow(1),
				style.Background(style.Transparent),
			))
		})
	})
	return root
}
