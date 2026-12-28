package chrome

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/icons"
	"my-tools/internal/components/text"
	"my-tools/internal/components/theme"
)

// TitleBar renders the draggable window title bar around the native controls.
func TitleBar(children func()) ui.Element {
	c := ui.Current()
	bar := c.TitleBar()
	el := ui.Row().DragWindow().Style(style.Of(
		style.Width(style.Fill),
		style.Height(theme.TitleBarHeight),
		style.Background(style.Palette.Background),
		style.Align(style.Center),
		style.Gap(7),
		style.Dynamic(func() style.Attr {
			b := bar.Get()
			h := theme.TitleBarHeight
			if b.Height > h {
				h = b.Height
			}
			return style.Of(
				style.Height(h),
				style.PaddingLeft(22+b.Left),
				style.PaddingRight(b.Right),
			)
		}),
	))
	return el.Children(func() {
		if children != nil {
			children()
		}
	})
}

// BrandMark renders the app icon at the given size.
func BrandMark(size float32) ui.Element {
	return ui.Image(icons.AppIcon).Style(style.Of(
		style.Width(size),
		style.Height(size),
	))
}

// Brand renders the app icon and name.
func Brand(title string) ui.Element {
	el := ui.Row().Style(style.Of(
		style.Gap(7),
		style.Align(style.Center),
	)).Children(func() {
		BrandMark(22)
		ui.Text(title).Style(style.Of(
			style.FontSize(theme.TextSize(13)),
			style.LetterSpacing(-0.2),
			style.TextColor(style.Palette.Text),
			style.NoWrap(true),
		))
	})
	return el
}

// Page renders a full-height page column.
func Page(children func()) ui.Element {
	el := ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Padding(14, 30, 30, 26),
		style.Align(style.Stretch),
	))
	return el.Children(children)
}

// PageScroll renders a scrolling page column.
func PageScroll(children func()) ui.Element {
	el := ui.ScrollView().Style(style.Of(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Grow(1),
		style.Padding(14, 30, 30, 26),
		style.Align(style.Stretch),
	))
	return el.Children(children)
}

// PageHeaderProps describes a page title block and optional count pill.
type PageHeaderProps struct {
	Title    string
	Subtitle string
	Meta     func() string
	MetaIcon *ui.SVG
	Actions  func()
}

// PageHeader renders the page heading row.
func PageHeader(p PageHeaderProps) ui.Element {
	el := ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.Align(style.Start),
		style.Justify(style.SpaceBetween),
		style.Gap(16),
		style.Padding(2, 2, 14, 2),
	)).Children(func() {
		ui.Column().Style(style.Of(style.Gap(6), style.Grow(1), style.MinWidth(0))).Children(func() {
			text.Text(p.Title, text.TextTitle)
			if p.Subtitle != "" {
				text.Text(p.Subtitle, text.TextMuted)
			}
		})
		if p.Meta != nil {
			ui.Row().Style(style.Of(
				style.Height(31),
				style.PaddingX(11),
				style.Gap(6),
				style.Align(style.Center),
				style.Background(style.Palette.Surface),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Border),
				style.Radius(6),
				style.Hover(style.BorderColor(style.Palette.BorderStrong)),
				theme.CardShadow(),
			)).Children(func() {
				if p.MetaIcon != nil {
					ui.Icon(p.MetaIcon).Style(style.Of(
						style.Width(14),
						style.Height(14),
						style.TextColor(style.Palette.TextMuted),
					))
				}
				ui.Text(p.Meta).Style(style.Of(
					style.FontSize(theme.TextSize(12)),
					style.FontWeight(style.Medium),
					style.TextColor(style.Palette.Text),
					style.NoWrap(true),
				))
			})
		}
		if p.Actions != nil {
			ui.Row().Style(style.Of(
				style.Align(style.Center),
				style.NoShrink(true),
			)).Children(p.Actions)
		}
	})
	return el
}
