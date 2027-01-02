package card

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/icons"
	"my-tools/internal/components/theme"
)

// Card renders a raised content panel.
// FlyoutSurface fills a frameless flyout with the main window background.
func FlyoutSurface(children func()) ui.Element {
	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(style.Palette.Background),
		style.TextColor(style.Palette.Text),
		style.Padding(14, 16, 12, 16),
		style.Gap(10),
	)).Children(children)
}

func Card(children func()) ui.Element {
	return cardWith(0, children)
}

// CardSized renders a card that fills up to maxWidth.
func CardSized(maxWidth float32, children func()) ui.Element {
	return cardWith(maxWidth, children)
}

func cardWith(maxWidth float32, children func()) ui.Element {
	t := theme.T()
	attrs := []style.Attr{
		style.Background(theme.CardSurface()),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius + 2),
		style.Padding(16, 18, 16, 18),
		style.Gap(10),
		style.Width(style.Fill),
		theme.CardShadow(),
	}
	if maxWidth > 0 {
		attrs = append(attrs, style.MaxWidth(maxWidth))
	}
	return ui.Column().Style(style.Of(attrs...)).Children(children)
}

// FloatingSurface fills a transparent frameless overlay window.
func FloatingSurface(children func()) ui.Element {
	t := theme.T()
	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(style.Palette.Surface),
		style.TextColor(style.Palette.Text),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius+8),
		style.Padding(14, 18, 14, 18),
	)).Children(children)
}

// CardFill is a flush card that fills and grows in a row or column.
func CardFill(children func()) ui.Element {
	t := theme.T()
	return ui.Column().Style(style.Of(
		style.Width(0),
		style.MinWidth(0),
		style.Height(style.Fill),
		style.Grow(1),
		style.Background(theme.CardSurface()),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius+2),
		style.Overflow(style.Clip),
		theme.CardShadow(),
	)).Children(children)
}

// SideCard renders a full-height fixed-width content card.
func SideCard(width func() float32, children func()) ui.Element {
	t := theme.T()
	return ui.Column().Style(style.Of(
		style.Width(width),
		style.MinWidth(0),
		style.Height(style.Fill),
		style.Background(theme.CardSurface()),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius+2),
		style.Overflow(style.Clip),
		theme.CardShadow(),
	)).Children(children)
}

// CardHeader renders a card's fixed header strip.
func CardHeader(children func()) ui.Element {
	el := ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.Height(58),
		style.Padding(15, 16, 13, 18),
		style.Gap(12),
		style.Align(style.Center),
		style.BorderWidth(0, 0, 1, 0),
		style.BorderColor(theme.BorderSoft()),
	))
	return el.Children(children)
}

// CardFooter renders a card's fixed footer strip.
func CardFooter(children func()) ui.Element {
	el := ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.Padding(12, 18, 12, 18),
		style.Gap(8),
		style.Align(style.Center),
		style.BorderWidth(1, 0, 0, 0),
		style.BorderColor(theme.BorderSoft()),
		style.Background(theme.CardSurface()),
	))
	return el.Children(children)
}

// Panel renders an inset surface for previews and secondary content.
func Panel(children func()) ui.Element {
	t := theme.T()
	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Background(theme.CardSurface()),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius),
		style.Padding(14, 15, 13, 15),
		style.Gap(10),
		theme.CardShadow(),
	)).Children(children)
}

// Row renders one bordered card row.
func Row(children func()) ui.Element {
	t := theme.T()
	return ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.MinHeight(44),
		style.Padding(8, 12, 8, 12),
		style.Gap(8),
		style.Align(style.Center),
		style.Justify(style.SpaceBetween),
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius+1),
	)).Children(children)
}

// RowList renders card rows in a vertically scrollable list.
func RowList(maxHeight float32, children func()) ui.Element {
	t := theme.T()
	return ui.ScrollView().Style(style.Of(
		style.Width(style.Fill),
		style.MaxHeight(maxHeight),
	)).Children(func() {
		ui.Column().Style(style.Of(
			style.Width(style.Fill),
			style.Padding(0, 14, 0, 0),
			style.Gap(t.Space(1)),
		)).Children(children)
	})
}

// GroupProps describes one expandable card row with nested rows.
type GroupProps struct {
	Label    string
	Open     *ui.Signal[bool]
	Header   func()
	Trailing func()
	Children func()
}

// Group renders a card row that expands to show nested rows.
func Group(p GroupProps) ui.Element {
	t := theme.T()
	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.MinHeight(44),
		style.Padding(8, 12, 8, 12),
		style.Gap(8),
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius+1),
	)).Children(func() {
		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Justify(style.SpaceBetween),
			style.Gap(8),
		)).Children(func() {
			toggle := ui.ButtonBase().Label(p.Label).Style(style.Of(
				style.Grow(1),
				style.MinWidth(0),
				style.Height(28),
				style.Padding(0),
				style.Gap(6),
				style.Align(style.Center),
				style.Justify(style.Start),
				style.Background(style.Transparent),
				style.BorderWidth(0),
				style.Cursor(style.CursorPointer),
				style.Hover(style.TextColor(style.Palette.Text)),
				style.Pressed(style.TextColor(style.Palette.TextMuted)),
			)).OnClick(func() {
				p.Open.Set(!p.Open.Peek())
			})
			toggle.Children(func() {
				ui.DynamicOn(p.Open.Get, func(open bool) {
					if open {
						icons.IconElement(icons.ChevronDown, 14)
						return
					}
					icons.IconElement(icons.ChevronRight, 14)
				})
				if p.Header != nil {
					p.Header()
				} else {
					ui.Text(p.Label)
				}
			})
			if p.Trailing != nil {
				p.Trailing()
			}
		})
		if p.Children != nil {
			ui.Show(p.Open.Get, func() {
				ui.Column().Style(style.Of(
					style.Width(style.Fill),
					style.Padding(6, 8, 6, 8),
					style.Gap(t.Space(1)),
					style.Background(style.Palette.Background),
					style.BorderWidth(1),
					style.BorderColor(style.Palette.Border),
					style.Radius(t.Radius),
				)).Children(p.Children)
			})
		}
	})
}
