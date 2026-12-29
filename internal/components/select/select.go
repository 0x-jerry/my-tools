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
	Value          *ui.Signal[string]
	OnChange       func()
	Options        []SelectOption
	OptionsFunc    func() []SelectOption
	Label          string
	Placeholder    string
	EmptyText      string
	Top            bool
	Compact        bool
	Plain          bool
	FillWidth      bool
	MinWidth       float32
	ActionLabel    string
	ActionIcon     *ui.SVG
	ActionDisabled func() bool
	OnAction       func()
	Searchable     bool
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
	options := func() []SelectOption {
		if p.OptionsFunc != nil {
			return p.OptionsFunc()
		}
		return p.Options
	}
	if p.Searchable {
		return searchableSelect(p, options)
	}
	open := ui.NewSignal(false)
	sel := ui.SelectBaseOpen(p.Value, open)
	height, paddingX, fontSize := selectDims(p)
	attrs := []style.Attr{
		style.Height(height),
		style.PaddingX(paddingX),
		style.Gap(8),
		style.Align(style.Center),
		style.Justify(style.SpaceBetween),
		style.Radius(5),
		style.FontSize(theme.TextSize(fontSize)),
		style.TextColor(style.Palette.Text),
		style.Cursor(style.CursorPointer),
	}
	if p.Plain {
		attrs = append(attrs,
			style.Background(style.Transparent),
			style.BorderWidth(0),
			style.Hover(style.Background(style.Palette.SurfaceHover)),
			style.Focused(style.Background(style.Palette.SurfaceHover)),
		)
	} else {
		attrs = append(attrs,
			style.Background(style.Palette.Surface),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Hover(style.BorderColor(style.Palette.BorderStrong)),
			style.Focused(style.BorderColor(style.Palette.Accent)),
		)
	}
	if p.FillWidth {
		attrs = append(attrs, style.Width(style.Fill), style.MinWidth(0))
	} else {
		attrs = append(attrs, style.Width(style.MaxContent))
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
		if p.FillWidth {
			labelAttrs = append(labelAttrs, style.Grow(1), style.MinWidth(0))
		} else {
			labelAttrs = append(labelAttrs, style.NoShrink(true))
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
		panel.Style(style.Of(panelStyleAttrs()...))
		ui.ScrollView().Style(style.Of(
			style.Width(style.Fill),
			style.MaxHeight(240),
		)).Children(func() {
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
		})
		if p.OnAction != nil && p.ActionLabel != "" {
			selectActionFooter(p)
		}
	}, ui.Placement{Side: side, Align: style.End, Offset: 5, MatchWidth: p.FillWidth})
	return sel.Trigger
}

func panelStyleAttrs() []style.Attr {
	return []style.Attr{
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(6),
		style.Padding(4),
		style.Gap(2),
		style.Shadow(
			style.BoxShadow{Y: 1, Blur: 2, Color: style.RGBA(15, 23, 42, 0.07)},
			style.BoxShadow{Y: 4, Blur: 12, Color: style.RGBA(15, 23, 42, 0.16)},
		),
	}
}

func actionDividerAttrs() []style.Attr {
	return []style.Attr{
		style.Height(1),
		style.Width(style.Fill),
		style.MarginTop(4),
		style.MarginBottom(4),
		style.Background(theme.BorderSoft()),
	}
}

func actionButtonAttrs() []style.Attr {
	return []style.Attr{
		style.Width(style.Fill),
		style.Height(30),
		style.PaddingX(8),
		style.Gap(8),
		style.Align(style.Center),
		style.Justify(style.Start),
		style.BorderWidth(0),
		style.Background(style.Transparent),
		style.Radius(4),
		style.FontSize(theme.TextSize(12)),
		style.TextColor(style.Palette.Text),
		style.Cursor(style.CursorPointer),
		style.Hover(style.Background(style.Palette.Accent.Alpha(0.10))),
		style.Pressed(style.Background(style.Palette.Accent.Alpha(0.16))),
		style.Disabled(style.Opacity(0.5), style.Cursor(style.CursorDefault)),
	}
}

func selectActionFooter(p SelectProps) {
	ui.Box().Style(style.Of(actionDividerAttrs()...))
	action := ui.Button("").Label(p.ActionLabel).OnClick(p.OnAction).Style(style.Of(actionButtonAttrs()...))
	if p.ActionDisabled != nil {
		action = action.Disabled(p.ActionDisabled)
	}
	action.Children(func() {
		if p.ActionIcon != nil {
			icons.IconElement(p.ActionIcon, 14)
		}
		ui.Text(p.ActionLabel).Style(style.Of(style.Grow(1), style.MinWidth(0), style.SingleLine(true)))
	})
}
