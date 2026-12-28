package selectbox

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/icons"
	"my-tools/internal/components/theme"
)

// SelectOption is one choice of a Select.
type SelectOption struct {
	Value string
	Label string
}

// SelectProps describes a styled select bound to a string signal.
type SelectProps struct {
	Value       *ui.Signal[string]
	OnChange    func()
	Options     []SelectOption
	OptionsFunc func() []SelectOption
	Label       string
	Placeholder string
	EmptyText   string
	Top         bool
	Compact     bool
	AutoWidth   bool
	MinWidth    float32
}

func selectedOptionLabel(options []SelectOption, value, placeholder string) string {
	for _, o := range options {
		if o.Value == value {
			return o.Label
		}
	}
	if len(options) > 0 {
		return options[0].Label
	}
	return placeholder
}

// Select renders a headless MyGo select with the app's look.
func Select(p SelectProps) ui.Element {
	open := ui.NewSignal(false)
	sel := ui.SelectBaseOpen(p.Value, open)
	height := theme.ControlHeight
	paddingX := float32(10)
	fontSize := float32(12.5)
	if p.Compact {
		height = 26
		paddingX = 7
		fontSize = 11
	}
	options := func() []SelectOption {
		if p.OptionsFunc != nil {
			return p.OptionsFunc()
		}
		return p.Options
	}
	attrs := []style.Attr{
		style.Height(height),
		style.PaddingX(paddingX),
		style.Gap(8),
		style.Align(style.Center),
		style.Justify(style.SpaceBetween),
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(5),
		style.FontSize(theme.TextSize(fontSize)),
		style.TextColor(style.Palette.Text),
		style.Cursor(style.CursorPointer),
		style.Hover(style.BorderColor(style.Palette.BorderStrong)),
		style.Focused(style.BorderColor(style.Palette.Accent)),
	}
	if p.AutoWidth {
		attrs = append(attrs, style.Width(style.MaxContent))
	} else {
		attrs = append(attrs, style.Width(style.Fill), style.MinWidth(0))
	}
	if p.MinWidth > 0 {
		attrs = append(attrs, style.MinWidth(p.MinWidth))
	}
	trigger := sel.Trigger.Label(p.Label).Style(style.Of(attrs...))
	if p.OnChange != nil {
		trigger = trigger.OnChange(p.OnChange)
	}
	trigger.Children(func() {
		labelAttrs := []style.Attr{
			style.SingleLine(true),
			style.TextColor(style.Palette.Text),
			style.When(func() bool { return len(options()) == 0 }, style.TextColor(style.Palette.TextMuted)),
		}
		if p.AutoWidth {
			labelAttrs = append(labelAttrs, style.NoShrink(true))
		} else {
			labelAttrs = append(labelAttrs, style.Grow(1), style.MinWidth(0))
		}
		ui.Text(func() string { return selectedOptionLabel(options(), p.Value.Get(), p.Placeholder) }).Style(style.Of(labelAttrs...))
		ui.Icon(icons.ChevronDown).Style(style.Of(
			style.Width(14),
			style.Height(14),
			style.NoShrink(true),
			style.TextColor(style.Palette.TextMuted),
			style.When(func() bool { return open.Get() }, style.Rotate(180)),
		))
	})
	side := ui.SideBottom
	if p.Top {
		side = ui.SideTop
	}
	sel.Popup(func(panel ui.Element) {
		panel.Style(style.Of(
			style.Background(style.Palette.Surface),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Radius(6),
			style.Padding(4),
			style.Gap(2),
			style.MaxHeight(300),
			style.Overflow(style.Scroll),
			style.Shadow(
				style.BoxShadow{Y: 1, Blur: 2, Color: style.RGBA(15, 23, 42, 0.07)},
				style.BoxShadow{Y: 4, Blur: 12, Color: style.RGBA(15, 23, 42, 0.16)},
			),
		))
		ui.Show(func() bool { return len(options()) == 0 && p.EmptyText != "" }, func() {
			ui.Text(p.EmptyText).Style(style.Of(
				style.PaddingX(8),
				style.PaddingY(6),
				style.FontSize(theme.TextSize(12)),
				style.TextColor(style.Palette.TextMuted),
			))
		})
		ui.For(options, func(opt SelectOption) string { return opt.Value }, func(opt SelectOption) {
			item := sel.Item(opt.Value)
			item.Label(opt.Label)
			item.Style(style.Of(
				style.Width(style.Fill),
				style.Height(30),
				style.PaddingX(8),
				style.Gap(8),
				style.Align(style.Center),
				style.Justify(style.SpaceBetween),
				style.BorderWidth(0),
				style.Background(style.Transparent),
				style.Radius(4),
				style.FontSize(theme.TextSize(12)),
				style.TextColor(style.Palette.Text),
				style.Cursor(style.CursorPointer),
				style.Hover(style.Background(style.Palette.Accent.Alpha(0.10))),
				style.Focused(style.Background(style.Palette.Accent.Alpha(0.10))),
				style.When(func() bool { return p.Value.Get() == opt.Value },
					style.TextColor(style.Palette.Accent),
				),
			))
			item.Children(func() {
				ui.Text(opt.Label).Style(style.Of(
					style.FontSize(theme.TextSize(12)),
					style.Grow(1),
					style.MinWidth(0),
					style.SingleLine(true),
					style.TextColor(style.Palette.Text),
					style.When(func() bool { return p.Value.Get() == opt.Value },
						style.TextColor(style.Palette.Accent),
					),
				))
				ui.Show(func() bool { return p.Value.Get() == opt.Value }, func() {
					ui.Icon(icons.Check).Style(style.Of(
						style.Width(13),
						style.Height(13),
						style.NoShrink(true),
						style.TextColor(style.Palette.Accent),
					))
				})
			})
		})
	}, ui.Placement{Side: side, Align: style.End, Offset: 5, MatchWidth: !p.AutoWidth})
	return sel.Trigger
}
