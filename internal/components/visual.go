package components

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LogoMark renders the app's solid accent mark.
func LogoMark(label string, size ...float32) ui.Element {
	t := theme()
	s := t.Space(10)
	if len(size) > 0 && size[0] > 0 {
		s = size[0]
	}
	return ui.Box().Style(style.Of(
		style.Width(s),
		style.Height(s),
		style.Background(style.Palette.Accent),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Accent),
		style.Radius(s*0.28),
		style.Align(style.Center),
		style.Justify(style.Center),
	)).Children(func() {
		ui.Text(label).Style(style.Of(
			style.FontSize(s*0.36),
			style.FontWeight(style.Bold),
			style.TextColor(style.Palette.AccentText),
		))
	})
}

// GlyphBadge renders a soft accent tile holding a short glyph or initials.
func GlyphBadge(label string, size float32) ui.Element {
	t := theme()
	if size <= 0 {
		size = t.Space(11)
	}
	return ui.Box().Style(style.Of(
		style.Width(size),
		style.Height(size),
		style.Background(style.Palette.Accent.Alpha(0.11)),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Accent.Alpha(0.18)),
		style.Radius(size*0.3),
		style.Align(style.Center),
		style.Justify(style.Center),
	)).Children(func() {
		ui.Text(label).Style(style.Of(
			style.FontSize(size*0.34),
			style.FontWeight(style.Semibold),
			style.TextColor(style.Palette.Accent),
		))
	})
}

// BrandProps describes the app identity block.
type BrandProps struct {
	Mark     string
	Title    string
	Subtitle string
	Large    bool
}

// Brand renders the app mark with its name and subtitle.
func Brand(p BrandProps) ui.Element {
	t := theme()
	size := t.Space(9)
	titleVariant := TextStrong
	subtitleVariant := TextCaption
	gap := t.Space(2)
	if p.Large {
		size = t.Space(12)
		titleVariant = TextTitle
		subtitleVariant = TextMuted
		gap = t.Space(3)
	}
	return ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.Gap(gap),
		style.Align(style.Center),
	)).Children(func() {
		LogoMark(p.Mark, size)
		Column(Layout{Grow: true, Gap: SpaceNone}, func() {
			if p.Title != "" {
				Text(p.Title, titleVariant)
			}
			if p.Subtitle != "" {
				Text(p.Subtitle, subtitleVariant)
			}
		})
	})
}

// HeroProps describes the home page welcome banner.
type HeroProps struct {
	Mark     string
	Eyebrow  string
	Title    string
	Subtitle string
}

// Hero renders a welcoming banner with a soft accent surface.
func Hero(p HeroProps) ui.Element {
	t := theme()
	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Background(style.Palette.Accent.Alpha(0.07)),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Accent.Alpha(0.16)),
		style.Radius(t.Radius+6),
		style.Padding(t.Space(5)),
		style.Gap(t.Space(2)),
	)).Children(func() {
		Row(Layout{Fill: true, Gap: SpaceMedium}, func() {
			LogoMark(p.Mark, t.Space(12))
			Column(Layout{Grow: true, Gap: SpaceNone}, func() {
				if p.Eyebrow != "" {
					Text(p.Eyebrow, TextOverline)
				}
				if p.Title != "" {
					Text(p.Title, TextTitle)
				}
				if p.Subtitle != "" {
					Text(p.Subtitle, TextMuted)
				}
			})
		})
	})
}
