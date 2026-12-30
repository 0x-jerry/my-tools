package chat

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/components/theme"
	"my-tools/tools/llm/controller"
)

func chatHeader(snap controller.Snapshot) (string, string) {
	if snap.Prompt.ID != 0 {
		return snap.Prompt.DisplayName(), "sparkles"
	}
	if snap.Provider.ID == 0 {
		return "", "chat"
	}
	meta := snap.Provider.Name
	if model := effectiveModel(snap); model != "" {
		if meta != "" {
			meta += " · "
		}
		meta += model
	}
	return meta, "chat"
}

func (st *state) renderHeader() {
	m := st.m
	ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.Height(58),
		style.Padding(10, 16, 10, 16),
		style.Gap(10),
		style.Align(style.Center),
		style.BorderWidth(0, 0, 1, 0),
		style.BorderColor(theme.BorderSoft()),
	)).Children(func() {
		ui.DynamicOn(st.icon.Get, func(name string) {
			components.Icon(components.IconByName(name), 30)
		})
		components.Column(components.Layout{Grow: true, GapPX: 1}, func() {
			components.TextClamped(st.title, 1, components.TextStrong)
			ui.Show(func() bool { return st.meta.Get() != "" }, func() {
				components.TextClamped(st.meta, 1, components.TextCaption)
			})
		})
		ui.Show(func() bool { return st.props.OnOpenWindow != nil }, func() {
			components.IconButton(components.IconButtonProps{
				Label:   m.LlmChatOpenWindow(),
				Icon:    components.IconByName("external-link"),
				OnClick: func() { st.props.OnOpenWindow() },
			})
		})
	})
}
