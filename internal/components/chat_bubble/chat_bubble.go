package chatbubble

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

// Role chooses the visual treatment of a chat bubble.
type Role int

const (
	RoleUser Role = iota
	RoleAssistant
)

// Props describes one message bubble.
type Props struct {
	Role     Role
	Children func()
}

// Bubble renders a user-aligned or assistant-aligned message container.
func Bubble(p Props) ui.Element {
	t := theme.T()
	if p.Role == RoleUser {
		return ui.Column().Style(style.Of(
			style.Width(style.Fill),
			style.Align(style.End),
		)).Children(func() {
			ui.Column().Style(style.Of(
				style.MaxWidth(560),
				style.MinWidth(0),
				style.Background(theme.AccentSoft()),
				style.BorderWidth(1),
				style.BorderColor(theme.AccentBorder()),
				style.Radius(t.Radius+4),
				style.Padding(10, 12, 10, 12),
				style.Gap(6),
			)).Children(p.Children)
		})
	}
	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Background(theme.SurfaceSubtle()),
		style.BorderWidth(1),
		style.BorderColor(theme.BorderSoft()),
		style.Radius(t.Radius+4),
		style.Padding(12, 14, 12, 14),
		style.Gap(8),
	)).Children(p.Children)
}
