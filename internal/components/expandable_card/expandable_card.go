package expandable_card

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/button"
	"my-tools/internal/components/card"
	"my-tools/internal/components/layout"
	"my-tools/internal/components/text"
	"my-tools/internal/components/theme"
	"my-tools/internal/components/visual"
)

// Props describes a card that toggles an inset list of detail lines.
type Props struct {
	Icon        *ui.SVG
	Title       string
	Description string
	ActionLabel string
	Lines       []string
}

// ExpandableCard renders a titled card with an action that reveals Lines.
func ExpandableCard(p Props) ui.Element {
	open := ui.NewSignal(false)
	return card.Card(func() {
		layout.Row(layout.Layout{
			Fill:  true,
			Gap:   layout.SpaceMedium,
			GapPX: 12,
		}, func() {
			visual.SubtleIcon(p.Icon, 40)
			layout.Column(layout.Layout{GapPX: 4, Grow: true}, func() {
				text.Text(p.Title, text.TextHeading)
				text.Text(p.Description, text.TextMuted)
			})
			button.Button(button.ButtonProps{
				Label:   p.ActionLabel,
				Variant: button.ButtonSecondary,
				OnClick: func() { open.Set(!open.Peek()) },
			})
		})
		ui.Show(open.Get, func() {
			t := theme.T()
			ui.Column().Style(style.Of(
				style.Width(style.Fill),
				style.Background(theme.SurfaceSubtle()),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Border),
				style.Radius(t.Radius),
				style.Padding(14, 15, 13, 15),
				style.Gap(10),
			)).Children(func() {
				for _, line := range p.Lines {
					text.Text(line, text.TextMuted)
				}
			})
		})
	})
}
