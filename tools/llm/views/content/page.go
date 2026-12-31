package content

import (
	"slices"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/llm/controller"
	"my-tools/tools/llm/locales"
	"my-tools/tools/llm/model"
	"my-tools/tools/llm/views/content/chat"
)

func Page(ctrl *controller.Controller, host tool.Host, openWindow func()) func() {
	return func() {
		c := ui.Current()
		initial := ctrl.Snapshot()
		st := &state{
			ctrl: ctrl, host: host, c: c, openWindow: openWindow,
			page: pageState{
				tab:    ui.NewSignal(string(controller.PageChats)),
				notice: ui.NewSignal(initial.Notice),
			},
			chats: chatsState{
				list:        ui.NewSignalFunc(initial.Chats, slices.Equal),
				rev:         ui.NewSignal(0),
				hasMore:     ui.NewSignal(initial.ChatsHasMore),
				active:      ui.NewSignal(initial.Chat),
				search:      ui.NewSignal(""),
				renaming:    ui.NewSignal(false),
				renameID:    ui.NewSignal(int64(0)),
				renameTxt:   ui.NewSignal(""),
				newChatOpen: ui.NewSignal(false),
				newPrompt:   ui.NewSignal(""),
				scroll:      ui.NewScrollState(),
			},
			prompts: promptsState{
				list:        ui.NewSignalFunc(initial.Prompts, slices.Equal),
				draftKey:    "none",
				draftOn:     ui.NewSignal(false),
				draftID:     ui.NewSignal(int64(0)),
				name:        ui.NewSignal(""),
				instruction: ui.NewSignal(""),
				provider:    ui.NewSignal(""),
				model:       ui.NewSignal(""),
				thinking:    ui.NewSignal(""),
				err:         ui.NewSignal(""),
				saved:       ui.NewSignal(false),
				models:      ui.NewSignalFunc(initial.PromptModels, slices.Equal),
				modelsBusy:  ui.NewSignal(initial.PromptModelsBusy),
				modelsError: ui.NewSignal(initial.PromptModelsError),
			},
			providers: providersState{
				list:        ui.NewSignalFunc(initial.Providers, func(a, b []model.Provider) bool { return slices.EqualFunc(a, b, model.Provider.Equal) }),
				draftKey:    "none",
				draftOn:     ui.NewSignal(false),
				draftID:     ui.NewSignal(int64(0)),
				name:        ui.NewSignal(""),
				base:        ui.NewSignal(""),
				key:         ui.NewSignal(""),
				keyVisible:  ui.NewSignal(false),
				model:       ui.NewSignal(""),
				thinking:    ui.NewSignal(""),
				err:         ui.NewSignal(""),
				saved:       ui.NewSignal(false),
				models:      ui.NewSignalFunc(initial.Models, slices.Equal),
				modelsBusy:  ui.NewSignal(initial.ModelsBusy),
				modelsError: ui.NewSignal(initial.ModelsError),
			},
		}
		var disposed atomic.Bool
		refresh := func() {
			if disposed.Load() {
				return
			}
			snap := ctrl.Snapshot()
			if !slices.Equal(st.chats.list.Peek(), snap.Chats) {
				st.chats.list.Set(snap.Chats)
				st.chats.rev.Set(st.chats.rev.Peek() + 1)
				st.chats.loadingMore = false
			}
			components.SetSignal(st.chats.hasMore, snap.ChatsHasMore)
			components.SetSlice(st.prompts.list, snap.Prompts)
			if !slices.EqualFunc(st.providers.list.Peek(), snap.Providers, model.Provider.Equal) {
				st.providers.list.Set(snap.Providers)
			}
			if st.chats.active.Peek() != snap.Chat {
				st.chats.active.Set(snap.Chat)
			}
			if st.page.notice.Peek() != snap.Notice {
				st.page.notice.Set(snap.Notice)
			}
			components.SetSlice(st.providers.models, snap.Models)
			components.SetSignal(st.providers.modelsBusy, snap.ModelsBusy)
			components.SetSignal(st.providers.modelsError, snap.ModelsError)
			components.SetSlice(st.prompts.models, snap.PromptModels)
			components.SetSignal(st.prompts.modelsBusy, snap.PromptModelsBusy)
			components.SetSignal(st.prompts.modelsError, snap.PromptModelsError)
			st.syncPromptDraft(snap)
			st.syncProviderDraft(snap)
			st.applyNav(snap)
			st.syncMainChat()
		}
		unwatch := ctrl.Subscribe(func() { c.Post(refresh) })
		ui.OnCleanup(func() {
			disposed.Store(true)
			unwatch()
			if st.page.mainChatID != 0 {
				st.ctrl.ClearMainChat(st.page.mainChatID)
			}
		})
		c.Post(refresh)

		ui.DynamicOn(components.SelectedLanguage, func(string) {
			st.m = locales.In(components.CurrentLocale())
			st.render()
		})
	}
}

func (st *state) applyNav(snap controller.Snapshot) {
	if snap.Nav.Revision == st.page.lastNav {
		return
	}
	st.page.lastNav = snap.Nav.Revision
	if snap.Nav.Page != "" {
		st.page.tab.Set(string(snap.Nav.Page))
	}
	if snap.Nav.Page == controller.PageChats && snap.Nav.ChatID != 0 {
		st.ctrl.OpenChat(snap.Nav.ChatID)
	}
}

func (st *state) render() {
	m := st.m
	components.Page(func() {
		components.Column(components.Layout{FillWidth: true, FillHeight: true, Grow: true, GapPX: 10}, func() {
			components.PageHeader(components.PageHeaderProps{
				Title: m.LlmTitle(), Subtitle: m.LlmSummary(),
				Actions: func() {
					components.Row(components.Layout{Gap: components.SpaceSmall}, func() {
						components.Button(components.ButtonProps{
							Label:   m.LlmSettingsButton(),
							Icon:    components.SettingsIcon(),
							Variant: components.ButtonSecondary,
							OnClick: func() {
								if st.host != nil {
									st.host.OpenSettings(controller.ToolID)
								}
							},
						})
						components.Segmented(components.SegmentedProps{
							Value: st.page.tab, Label: m.LlmTitle(),
							Options: []components.SegmentedOption{
								{Value: string(controller.PageChats), Label: m.LlmTabChats()},
								{Value: string(controller.PagePrompts), Label: m.LlmTabPrompts()},
								{Value: string(controller.PageProviders), Label: m.LlmTabProviders()},
							},
						})
					})
				},
			})
			ui.Show(func() bool { return noticeText(m, st.page.notice.Get()) != "" }, func() {
				components.Alert(func() string { return noticeText(m, st.page.notice.Get()) }, components.AlertInfo)
			})
			ui.DynamicOn(st.page.tab.Get, func(tab string) {
				st.syncMainChat()
				switch tab {
				case string(controller.PagePrompts):
					st.renderPromptsTab()
				case string(controller.PageProviders):
					st.renderProvidersTab()
				default:
					st.renderChatsTab()
				}
			})
			st.renderRenameModal()
			st.renderNewChatModal()
		})
	})
}

func noticeText(m locales.Messages, n controller.Notice) string {
	switch n.Kind {
	case "missing-agent":
		return m.LlmNoticeMissingAgent()
	case "invalid-agent":
		return m.LlmNoticeInvalidAgent()
	case "unknown-agent":
		return m.LlmNoticeUnknownAgent(n.Detail)
	default:
		return ""
	}
}

func chatBody(st *state) func() {
	return chat.Body(chat.Props{
		Ctrl: st.ctrl, Host: st.host,
		OnOpenProviders: func() { st.page.tab.Set(string(controller.PageProviders)) },
		OnOpenWindow:    st.openWindow,
	})
}

func (st *state) syncMainChat() {
	want := int64(0)
	if st.page.tab.Peek() == string(controller.PageChats) {
		want = st.ctrl.Snapshot().Chat.ID
	}
	if want == st.page.mainChatID {
		return
	}
	if st.page.mainChatID != 0 {
		st.ctrl.ClearMainChat(st.page.mainChatID)
	}
	if want != 0 {
		st.ctrl.SetMainChat(want)
	}
	st.page.mainChatID = want
}
