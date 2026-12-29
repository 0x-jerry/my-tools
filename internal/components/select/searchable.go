package selectbox

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/icons"
	"my-tools/internal/components/language"
	"my-tools/internal/components/theme"
)

func selectDims(p SelectProps) (height, paddingX, fontSize float32) {
	height, paddingX, fontSize = theme.ControlHeight, 10, 12.5
	if p.Compact {
		height, paddingX, fontSize = 26, 7, 11
	}
	return height, paddingX, fontSize
}

func searchableSelect(p SelectProps, options func() []SelectOption) ui.Element {
	height, paddingX, fontSize := selectDims(p)
	selectedLabel := func() string {
		return selectedOptionLabel(options(), p.Value.Peek(), "")
	}
	search := ui.NewSignal(ui.Untrack(selectedLabel))
	var cb *ui.ComboboxParts
	ui.WatchFunc(p.Value.Get, func(value, _ string) {
		label := ui.Untrack(func() string { return selectedOptionLabel(options(), value, "") })
		if search.Peek() != label {
			search.Set(label)
		}
	}, nil)
	boxAttrs := []style.Attr{style.Position(style.Relative)}
	if p.FillWidth {
		boxAttrs = append(boxAttrs, style.Width(style.Fill), style.MinWidth(0))
	}
	if p.MinWidth > 0 {
		boxAttrs = append(boxAttrs, style.MinWidth(p.MinWidth))
	}
	box := ui.Box().Style(style.Of(boxAttrs...))
	box.Children(func() {
		cb = ui.ComboboxBase(search)
		ui.Watch(cb.Open, func(isOpen, _ bool) {
			if isOpen {
				return
			}
			if label := ui.Untrack(selectedLabel); search.Peek() != label {
				search.Set(label)
			}
		})
		cb.Input.OnClick(func() {
			if !cb.Open() {
				cb.SetOpen(true)
				cb.Input.SetTextSelection(0, utf8.RuneCountInString(search.Peek()))
			}
		})
		cb.Input.OnFocus(func(in bool) {
			if in {
				cb.Input.SetTextSelection(0, utf8.RuneCountInString(search.Peek()))
			}
		})
		placeholder := p.Placeholder
		if placeholder == "" {
			placeholder = language.M().SearchPlaceholder()
		}
		cb.Input.Label(p.Label)
		cb.Input.Placeholder(placeholder)
		cb.Input.Style(style.Of(
			style.Height(height),
			style.PaddingLeft(paddingX),
			style.PaddingRight(28),
			style.Background(style.Palette.Surface),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Radius(5),
			style.FontSize(theme.TextSize(fontSize)),
			style.TextColor(style.Palette.Text),
			style.Hover(style.BorderColor(style.Palette.BorderStrong)),
			style.Focused(style.Background(style.Palette.Surface), style.BorderColor(style.Palette.Accent)),
		))
		if p.FillWidth {
			cb.Input.Style(style.Width(style.Fill), style.MinWidth(0))
		}
		ui.Box().AccessHidden(true).IgnoreInput(true).Style(style.Of(
			style.Position(style.Absolute),
			style.Right(8),
			style.Top((height-14)/2),
			style.Width(14),
			style.Height(14),
			style.TextColor(style.Palette.TextMuted),
		)).Children(func() {
			ui.Icon(icons.ChevronDown).Style(style.Of(
				style.Width(14),
				style.Height(14),
				style.When(func() bool { return cb.Open() }, style.Rotate(180)),
			))
		})
		cb.Popup(func(panel ui.Element) {
			panel.Style(style.Of(panelStyleAttrs()...))
			ui.ScrollView().Style(style.Of(
				style.Width(style.Fill),
				style.MaxHeight(240),
			)).Children(func() {
				if p.EmptyText != "" {
					cb.Empty(func() {
						ui.Text(p.EmptyText).Style(style.Of(
							style.PaddingX(8),
							style.PaddingY(6),
							style.FontSize(theme.TextSize(12)),
							style.TextColor(style.Palette.TextMuted),
						))
					})
				}
				ui.For(filteredOptions(p, options, cb), func(opt SelectOption) string { return opt.Value }, func(opt SelectOption) {
					item := cb.Item(opt.Label)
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
						style.Checked(style.Background(style.Palette.Accent.Alpha(0.10))),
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
					item.OnClick(func() {
						if p.Value.Peek() != opt.Value {
							p.Value.Set(opt.Value)
						}
						if p.OnChange != nil {
							p.OnChange()
						}
					})
				})
			})
			if p.OnAction != nil && p.ActionLabel != "" {
				selectActionFooter(p)
			}
		})
	})
	return box
}

func filteredOptions(p SelectProps, options func() []SelectOption, cb *ui.ComboboxParts) func() []SelectOption {
	return func() []SelectOption {
		items := options()
		query := strings.ToLower(strings.TrimSpace(cb.Filter()))
		if query == "" {
			return items
		}
		out := make([]SelectOption, 0, len(items))
		for _, opt := range items {
			if strings.Contains(strings.ToLower(opt.Label), query) || strings.Contains(strings.ToLower(opt.Value), query) {
				out = append(out, opt)
			}
		}
		return out
	}
}
