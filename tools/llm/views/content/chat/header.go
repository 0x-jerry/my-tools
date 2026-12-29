package chat

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/llm/controller"
	"my-tools/tools/llm/model"
)

func PromptIcon(p model.Prompt) string {
	if p.Icon != "" && components.IconExists(p.Icon) {
		return p.Icon
	}
	return "sparkles"
}

func chatHeader(snap controller.Snapshot) (string, string) {
	if snap.Prompt.ID != 0 {
		return snap.Prompt.DisplayName(), PromptIcon(snap.Prompt)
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
	components.Column(components.Layout{
		FillWidth: true, PadTop: 10, PadRight: 16, PadBottom: 10, PadLeft: 16,
	}, func() {
		components.Row(components.Layout{FillWidth: true, GapPX: 10}, func() {
			ui.DynamicOn(st.icon.Get, func(name string) {
				components.IconBadge(components.IconByName(name), 30)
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
	})
	components.Divider()
}
