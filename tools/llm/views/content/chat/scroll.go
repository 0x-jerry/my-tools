package chat

import (
	"math"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

func (st *state) renderMessages() {
	m := st.m
	components.ScrollPane(components.ScrollPaneProps{
		Layout: components.Layout{
			FillWidth: true, Grow: true, GapPX: 14,
			PadTop: 16, PadRight: 18, PadBottom: 16, PadLeft: 18,
		},
		Scroll:   st.scroll,
		OnScroll: st.handleScroll,
		Overlay: func() {
			ui.Show(func() bool {
				return !st.follow.Get() && st.scroll.MaxY() > st.scroll.Y()+1
			}, func() {
				components.IconButton(components.IconButtonProps{
					Label: m.LlmChatScrollBottom(), Icon: components.IconByName("arrow-down"),
					Size: 34, Floating: true,
					OnClick: st.scrollToBottom,
				})
			})
		},
		Children: func() {
			ui.Show(func() bool { return len(st.ids.Get()) == 0 }, func() {
				components.Column(components.Layout{FillWidth: true, PadTop: 32}, func() {
					components.EmptyState(components.EmptyStateProps{
						Icon: components.IconByName("chat"), Title: m.LlmChatEmptyTitle(), Message: m.LlmChatEmptyMessage(),
					})
				})
			})
			ui.For(st.ids, func(id int64) int64 { return id }, func(id int64) {
				st.renderMessage(id)
			})
		},
	})
}

func (st *state) handleScroll(ev ui.ScrollEvent) bool {
	if ev.DY < 0 && st.scroll.MaxY() > 0 {
		components.SetSignal(st.follow, false)
	}
	return false
}

func (st *state) scrollToBottom() {
	components.SetSignal(st.follow, true)
	st.scroll.ScrollTo(0, math.MaxFloat32, ui.Smooth)
}

func (st *state) jumpToBottom() {
	components.SetSignal(st.follow, true)
	st.scroll.ScrollTo(0, math.MaxFloat32)
}

func (st *state) pauseFollow() {
	components.SetSignal(st.follow, false)
	st.scroll.ScrollTo(0, st.scroll.Y())
}
