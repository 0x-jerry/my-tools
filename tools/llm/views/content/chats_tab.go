package content

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/llm/locales"
	"my-tools/tools/llm/model"
)

type chatGroup struct {
	key   string
	title string
	chats []model.Chat
}

func (st *state) renderChatsTab() {
	m := st.m
	components.Row(components.Layout{FillWidth: true, Grow: true, GapPX: 10}, func() {
		components.SideCard(func() float32 { return sidePanelWidth }, func() {
			components.Column(components.Layout{
				FillWidth: true, Grow: true, GapPX: 10,
				PadTop: 14, PadBottom: 12,
			}, func() {
				components.Row(components.Layout{FillWidth: true, Between: true, PadLeft: 12, PadRight: 12}, func() {
					components.Text(m.LlmTabChats(), components.TextHeading)
					components.Button(components.ButtonProps{
						Label: m.LlmChatNew(), Variant: components.ButtonSecondary,
						Icon:    components.IconByName("plus"),
						OnClick: st.openNewChat,
					})
				})
				components.Row(components.Layout{FillWidth: true, PadLeft: 12, PadRight: 12}, func() {
					components.SearchInput(components.SearchInputProps{
						Value: st.chats.search, Label: m.LlmChatsSearchLabel(), Placeholder: m.LlmChatsSearchPlaceholder(),
						Width: func() float32 { return sidePanelWidth - 24 },
						OnChange: func() {
							st.chats.loadingMore = false
							_ = st.ctrl.SearchChats(st.chats.search.Peek())
							st.chats.scroll.ScrollTo(0, 0)
						},
					})
				})
				st.renderChatList()
			})
		})
		components.CardFill(func() {
			chatBody(st)()
		})
	})
}

func (st *state) openNewChat() {
	prompts := st.prompts.list.Peek()
	value := ""
	if len(prompts) > 0 {
		value = strconv.FormatInt(prompts[0].ID, 10)
	}
	st.chats.newPrompt.Set(value)
	st.chats.newChatOpen.Set(true)
}

func (st *state) renderChatList() {
	m := st.m
	components.ScrollPane(components.ScrollPaneProps{
		Layout:   components.Layout{FillWidth: true, Grow: true, GapPX: 2, PadLeft: 12, PadRight: 12},
		Scroll:   st.chats.scroll,
		OnScroll: st.handleChatScroll,
		Children: func() {
			ui.DynamicOn(st.chats.rev.Get, func(int) {
				chats := st.chats.list.Peek()
				if len(chats) == 0 {
					components.Column(components.Layout{FillWidth: true, PadTop: 28}, func() {
						components.EmptyState(components.EmptyStateProps{Icon: components.IconByName("chat"), Title: m.LlmChatsEmpty()})
					})
					return
				}
				for _, group := range groupChats(chats, time.Now()) {
					components.Column(components.Layout{FillWidth: true, GapPX: 2, PadTop: 5}, func() {
						components.Text(groupTitle(m, group.key), components.TextOverline)
						for _, item := range group.chats {
							chat := item
							ui.DynamicOn(func() string { return chatItemIcon(chat.PromptID, st.prompts.list.Get()) }, func(icon string) {
								components.ListItem(components.ListItemProps{
									Title: chat.Title, Subtitle: chatTime(chat.UpdatedAt),
									Icon:            components.IconByName(icon),
									Selected:        func() bool { return st.chats.active.Get().ID == chat.ID },
									OnClick:         func() { st.openChat(chat.ID) },
									TrailingOnHover: true,
									Trailing: func() {
										components.IconButton(components.IconButtonProps{
											Label: m.LlmChatRename() + " " + chat.Title, Icon: components.IconByName("square-pen"), Size: 26,
											OnClick: func() {
												st.chats.renameID.Set(chat.ID)
												st.chats.renameTxt.Set(chat.Title)
												st.chats.renaming.Set(true)
											},
										})
										components.IconButton(components.IconButtonProps{
											Label: m.LlmDelete() + " " + chat.Title, Icon: components.IconByName("trash"), Size: 26,
											OnClick: func() {
												st.confirm(tool.ConfirmRequest{
													Title: m.LlmDeleteChatTitle(), Message: m.LlmDeleteChatMessage(),
													ConfirmLabel: m.LlmConfirmDelete(), Danger: true,
												}, func() { _ = st.ctrl.DeleteChat(chat.ID) })
											},
										})
									},
								})
							})
						}
					})
				}
				if !st.chats.hasMore.Peek() {
					ui.Row().Style(style.Of(
						style.Width(style.Fill),
						style.Padding(10, 0, 10, 0),
						style.Justify(style.Center),
					)).Children(func() {
						components.Text(m.LlmChatsAllLoaded(), components.TextCaption)
					})
				}
			})
		},
	})
}

func (st *state) handleChatScroll(ev ui.ScrollEvent) bool {
	if ev.DY <= 0 || st.chats.loadingMore || !st.chats.hasMore.Peek() {
		return false
	}
	maxY := st.chats.scroll.MaxY()
	if maxY <= 0 || st.chats.scroll.Y()+ev.DY < maxY-160 {
		return false
	}
	st.chats.loadingMore = true
	if err := st.ctrl.LoadMoreChats(); err != nil {
		st.chats.loadingMore = false
	}
	return false
}

func chatItemIcon(promptID int64, prompts []model.Prompt) string {
	for _, p := range prompts {
		if p.ID == promptID {
			return "sparkles"
		}
	}
	return "chat"
}

func chatTime(ts int64) string {
	t := time.Unix(ts, 0)
	now := time.Now()
	if t.Year() == now.Year() && t.YearDay() == now.YearDay() {
		return t.Format("15:04")
	}
	if t.Year() == now.Year() {
		return t.Format("01-02")
	}
	return t.Format("2006-01-02")
}

func groupChats(chats []model.Chat, now time.Time) []chatGroup {
	day := func(t time.Time) string { return t.Format("2006-01-02") }
	today := day(now)
	yesterday := day(now.AddDate(0, 0, -1))
	var groups []chatGroup
	for _, c := range chats {
		d := day(time.Unix(c.UpdatedAt, 0))
		key := "earlier"
		switch d {
		case today:
			key = "today"
		case yesterday:
			key = "yesterday"
		}
		if len(groups) == 0 || groups[len(groups)-1].key != key {
			groups = append(groups, chatGroup{key: key})
		}
		groups[len(groups)-1].chats = append(groups[len(groups)-1].chats, c)
	}
	return groups
}

func groupTitle(m locales.Messages, key string) string {
	switch key {
	case "today":
		return m.LlmChatsToday()
	case "yesterday":
		return m.LlmChatsYesterday()
	default:
		return m.LlmChatsEarlier()
	}
}
