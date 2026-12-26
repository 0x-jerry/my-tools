package components

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ListProps describes a virtualized list bound to an item signal.
type ListProps[T any, K comparable] struct {
	Items      *ui.Signal[[]T]
	Key        func(T) K
	Selected   *ui.Signal[K]
	Row        func(T)
	OnActivate func(T)
	Label      string
	EmptyGlyph string
	EmptyTitle string
	EmptyText  string
}

// List wraps MyGo's virtualized list with app styling.
func List[T any, K comparable](p ListProps[T, K]) ui.Element {
	t := theme()
	empty := p.EmptyText
	if empty == "" {
		empty = "暂无内容"
	}
	return ui.Box().Style(style.Of(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Grow(1),
	)).Children(func() {
		ui.Show(func() bool { return len(p.Items.Get()) == 0 }, func() {
			EmptyState(EmptyStateProps{
				Glyph:   p.EmptyGlyph,
				Title:   p.EmptyTitle,
				Message: empty,
			})
		}, func() {
			rowStyle := style.Of(
				style.PaddingY(t.Space(2)),
				style.PaddingX(t.Space(3)),
				style.BorderWidth(0, 0, 1, 0),
				style.BorderColor(style.Palette.Border.Alpha(0.7)),
				style.Cursor(style.CursorPointer),
				style.Hover(style.Background(style.Palette.SurfaceHover)),
			)
			el := ui.List(p.Items, p.Key, func(item T, _ ui.ListRow) {
				if p.Row != nil {
					p.Row(item)
				}
			})
			el.RowHeight(t.Space(20))
			el.RowStyle(rowStyle)
			el.SelectionColor(style.Palette.Accent.Alpha(0.11))
			el.SelectionTextColor(style.Palette.Text)
			if p.Selected != nil {
				el.Select(p.Selected)
			}
			if p.OnActivate != nil {
				el.OnActivate(p.OnActivate)
			}
			if p.Label != "" {
				el.Label(p.Label)
			}
			el.Style(style.Of(
				style.Width(style.Fill),
				style.Height(style.Fill),
				style.Grow(1),
				style.Background(style.Palette.Surface),
			))
		})
	})
}
