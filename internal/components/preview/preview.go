package preview

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/card"
	"my-tools/internal/components/icons"
	"my-tools/internal/components/language"
	"my-tools/internal/components/text"
	"my-tools/internal/components/theme"
)

// PreviewPanel renders the bordered article card of a vocabulary preview.
func PreviewPanel(children func()) ui.Element {
	return card.Panel(children)
}

// PreviewTitleRowProps describes the title row and its source badge.
type PreviewTitleRowProps struct {
	Term         func() string
	Source       func() string
	SourceURL    func() string
	OnOpenSource func(url string)
}

// PreviewTitleRow renders the large term and its source badge.
func PreviewTitleRow(p PreviewTitleRowProps) ui.Element {
	row := ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.MinHeight(28),
		style.Align(style.End),
		style.Justify(style.SpaceBetween),
		style.GapX(9),
		style.GapY(6),
		style.Wrap(true),
	))
	row.Children(func() {
		text.Text(p.Term, text.TextDisplay)
		badgeBtn := ui.ButtonBase().Label(language.M().PreviewOpenSource()).Style(style.Of(
			style.Align(style.Center),
			style.Gap(4),
			style.FontSize(theme.TextSize(10.5)),
			style.LineHeight(1),
			style.TextColor(style.Palette.TextMuted),
			style.Background(theme.SurfaceSubtle()),
			style.BorderWidth(1),
			style.BorderColor(theme.BorderSoft()),
			style.Radius(999),
			style.AlignSelf(style.Start),
			style.PaddingX(7),
			style.PaddingY(4),
			style.NoWrap(true),
			style.Cursor(style.CursorPointer),
			style.Hover(
				style.BorderColor(style.Palette.BorderStrong),
				style.TextColor(style.Palette.Accent),
			),
			style.Pressed(style.Background(style.Palette.SurfacePressed)),
			style.Disabled(style.Cursor(style.CursorDefault), style.Opacity(0.6)),
		))
		badgeBtn.Disabled(func() bool { return p.SourceURL == nil || p.SourceURL() == "" })
		badgeBtn.OnClick(func() {
			if p.OnOpenSource == nil || p.SourceURL == nil {
				return
			}
			if url := p.SourceURL(); url != "" {
				p.OnOpenSource(url)
			}
		})
		badgeBtn.Children(func() {
			ui.Text(func() string { return language.M().PreviewSource(p.Source()) })
			icons.IconElement(icons.ExternalLink, 11)
		})
	})
	return row
}

// PreviewSection renders an eyebrow heading followed by its content.
func PreviewSection(title string, children func()) ui.Element {
	col := ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Gap(7),
	))
	col.Children(func() {
		text.Text(title, text.TextOverline)
		if children != nil {
			children()
		}
	})
	return col
}

// DefinitionRow renders a part-of-speech badge and a definition.
func DefinitionRow(part, meaning string) ui.Element {
	row := ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.Align(style.Start),
		style.Gap(8),
	))
	row.Children(func() {
		if part != "" {
			ui.Text(part).Style(style.Of(
				style.MinWidth(42),
				style.Height(19),
				style.PaddingX(6),
				style.LineHeight(19.0/10),
				style.FontSize(theme.TextSize(10)),
				style.TextAlign(style.Center),
				style.TextColor(style.Palette.Accent),
				style.Background(theme.AccentSoft()),
				style.BorderWidth(1),
				style.BorderColor(theme.AccentBorder()),
				style.Radius(999),
			))
		}
		ui.Text(meaning).Style(style.Of(
			style.Grow(1),
			style.MinWidth(0),
			style.FontSize(theme.TextSize(12)),
			style.LineHeight(1.5),
			style.TextColor(style.Palette.Text),
		))
	})
	return row
}

// PreviewPlaceholder renders the dashed empty preview state.
func PreviewPlaceholder(message string) ui.Element {
	col := ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.MinHeight(150),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Padding(12),
		style.BorderWidth(1),
		style.BorderStyle(style.Dashed),
		style.BorderColor(style.Palette.Border),
		style.Radius(6),
	))
	col.Children(func() {
		ui.Text(message).Style(style.Of(
			style.FontSize(theme.TextSize(12)),
			style.TextColor(style.Palette.TextMuted),
			style.TextAlign(style.Center),
		))
	})
	return col
}

// FormNoteProps describes the lookup hint box.
type FormNoteProps struct {
	Text func() string
}

// FormNote renders the inline hint with an accent sparkle icon.
func FormNote(p FormNoteProps) ui.Element {
	row := ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.Align(style.Start),
		style.Gap(6),
		style.Padding(9, 10, 9, 10),
		style.Background(theme.SurfaceSubtle()),
		style.BorderWidth(1),
		style.BorderColor(theme.BorderSoft()),
		style.Radius(6),
	))
	row.Children(func() {
		ui.Icon(icons.Sparkles).Style(style.Of(
			style.Width(13),
			style.Height(13),
			style.TextColor(style.Palette.Accent),
		))
		ui.Text(p.Text).Style(style.Of(
			style.Grow(1),
			style.FontSize(theme.TextSize(11)),
			style.LineHeight(1.45),
			style.TextColor(style.Palette.TextMuted),
		))
	})
	return row
}

// PronounceButtonProps describes the clickable phonetic audio button.
type PronounceButtonProps struct {
	Label    func() string
	Text     func() string
	Disabled func() bool
	OnClick  func()
}

// PronounceButton renders the audio playback trigger showing the phonetic.
func PronounceButton(p PronounceButtonProps) ui.Element {
	btn := ui.ButtonBase().Label(p.Label).Style(style.Of(
		style.Height(24),
		style.PaddingX(8),
		style.Gap(5),
		style.AlignSelf(style.Start),
		style.Align(style.Center),
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(5),
		style.TextColor(style.Palette.Accent),
		style.FontSize(theme.TextSize(11.5)),
		style.FontWeight(style.Medium),
		style.Cursor(style.CursorPointer),
		style.Hover(
			style.BorderColor(style.Palette.BorderStrong),
			style.TextColor(style.Palette.AccentHover),
		),
		style.Disabled(
			style.Opacity(0.5),
			style.Cursor(style.CursorDefault),
		),
	))
	if p.Disabled != nil {
		btn = btn.Disabled(p.Disabled)
	}
	if p.OnClick != nil {
		btn = btn.OnClick(p.OnClick)
	}
	btn.Children(func() {
		icons.IconElement(icons.Volume, 13)
		ui.Text(p.Text).Style(style.Of(
			style.FontSize(theme.TextSize(11.5)),
			style.FontWeight(style.Medium),
			style.TextColor(style.Palette.Accent),
			style.NoWrap(true),
		))
	})
	return btn
}
