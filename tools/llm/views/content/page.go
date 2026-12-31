package content

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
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
			setBool(st.chats.hasMore, snap.ChatsHasMore)
			setSlice(st.prompts.list, snap.Prompts)
			if !slices.EqualFunc(st.providers.list.Peek(), snap.Providers, model.Provider.Equal) {
				st.providers.list.Set(snap.Providers)
			}
			if st.chats.active.Peek() != snap.Chat {
				st.chats.active.Set(snap.Chat)
			}
			if st.page.notice.Peek() != snap.Notice {
				st.page.notice.Set(snap.Notice)
			}
			setSlice(st.providers.models, snap.Models)
			setBool(st.providers.modelsBusy, snap.ModelsBusy)
			setString(st.providers.modelsError, snap.ModelsError)
			setSlice(st.prompts.models, snap.PromptModels)
			setBool(st.prompts.modelsBusy, snap.PromptModelsBusy)
			setString(st.prompts.modelsError, snap.PromptModelsError)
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

func (st *state) syncPromptDraft(snap controller.Snapshot) {
	d := snap.PromptDraft
	key := "none"
	if d != nil {
		key = fmt.Sprintf("%d", d.ID)
	}
	if key != st.prompts.draftKey {
		st.prompts.draftKey = key
		if d == nil {
			setBool(st.prompts.draftOn, false)
			setInt(st.prompts.draftID, 0)
		} else {
			setBool(st.prompts.draftOn, true)
			setInt(st.prompts.draftID, d.ID)
			st.prompts.name.Set(d.Name)
			st.prompts.instruction.Set(d.Instruction)
			st.prompts.provider.Set(fmt.Sprintf("%d", d.ProviderID))
			st.prompts.model.Set(d.ModelOverride)
			st.prompts.thinking.Set(d.ThinkingLevel)
		}
	}
	setString(st.prompts.err, snap.PromptError)
}

func (st *state) syncProviderDraft(snap controller.Snapshot) {
	d := snap.ProviderDraft
	key := "none"
	if d != nil {
		key = fmt.Sprintf("%d", d.ID)
	}
	if key != st.providers.draftKey {
		st.providers.draftKey = key
		if d == nil {
			setBool(st.providers.draftOn, false)
			setInt(st.providers.draftID, 0)
		} else {
			setBool(st.providers.draftOn, true)
			setInt(st.providers.draftID, d.ID)
			st.providers.name.Set(d.Name)
			st.providers.base.Set(d.BaseURL)
			st.providers.key.Set(d.APIKey)
			st.providers.model.Set(d.Model)
			st.providers.thinking.Set(d.ThinkingLevel)
		}
	}
	setString(st.providers.err, snap.ProviderError)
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

func (st *state) renderNewChatModal() {
	m := st.m
	components.ModalDialog(components.ModalDialogProps{
		Open:         st.chats.newChatOpen,
		Width:        360,
		Title:        func() string { return m.LlmChatNew() },
		CancelLabel:  m.LlmCancel(),
		ConfirmLabel: m.LlmNewChatStart(),
		OnConfirm: func() {
			promptID, err := strconv.ParseInt(st.chats.newPrompt.Peek(), 10, 64)
			if err != nil || promptID == 0 {
				return
			}
			_, _ = st.ctrl.NewChat(m.LlmChatUntitled(), promptID)
		},
		Children: func() {
			components.Select(components.SelectProps{
				Value:       st.chats.newPrompt,
				Label:       m.LlmPromptSelect(),
				Placeholder: m.LlmPromptSelect(),
				EmptyText:   m.LlmPromptListEmpty(),
				FillWidth:   true,
				OptionsFunc: func() []components.SelectOption {
					prompts := st.prompts.list.Get()
					options := make([]components.SelectOption, 0, len(prompts))
					for _, p := range prompts {
						options = append(options, components.SelectOption{
							Value: strconv.FormatInt(p.ID, 10), Label: p.DisplayName(),
						})
					}
					return options
				},
			})
		},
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

func (st *state) renderRenameModal() {
	m := st.m
	components.ModalDialog(components.ModalDialogProps{
		Open: st.chats.renaming, Title: func() string { return m.LlmChatRenameTitle() },
		CancelLabel: m.LlmCancel(), ConfirmLabel: m.LlmChatRename(),
		OnConfirm: func() {
			_ = st.ctrl.RenameChat(st.chats.renameID.Peek(), st.chats.renameTxt.Peek())
		},
		Children: func() {
			components.TextInput(components.TextInputProps{Value: st.chats.renameTxt, Label: m.LlmChatRenameLabel()})
		},
	})
}

func (st *state) confirm(req tool.ConfirmRequest, action func()) {
	if st.host == nil {
		action()
		return
	}
	st.host.Confirm(req, action)
}

func (st *state) openChat(id int64) {
	st.ctrl.OpenChat(id)
}

func (st *state) selectPrompt(id int64) {
	st.prompts.saved.Set(false)
	if st.ctrl.Dirty() {
		st.confirm(tool.ConfirmRequest{
			Title: st.m.LlmLeaveTitle(), Message: st.m.LlmDiscardSwitch(),
			ConfirmLabel: st.m.LlmLeaveConfirm(), Danger: true,
		}, func() { st.ctrl.EditPromptDraft(id) })
		return
	}
	st.ctrl.EditPromptDraft(id)
}

func (st *state) newPrompt() {
	st.prompts.saved.Set(false)
	if st.ctrl.Dirty() {
		st.confirm(tool.ConfirmRequest{
			Title: st.m.LlmLeaveTitle(), Message: st.m.LlmDiscardSwitch(),
			ConfirmLabel: st.m.LlmLeaveConfirm(), Danger: true,
		}, st.ctrl.NewPromptDraft)
		return
	}
	st.ctrl.NewPromptDraft()
}

func (st *state) selectProvider(id int64) {
	st.providers.saved.Set(false)
	if st.ctrl.Dirty() {
		st.confirm(tool.ConfirmRequest{
			Title: st.m.LlmLeaveTitle(), Message: st.m.LlmDiscardSwitch(),
			ConfirmLabel: st.m.LlmLeaveConfirm(), Danger: true,
		}, func() { st.ctrl.EditProviderDraft(id) })
		return
	}
	st.ctrl.EditProviderDraft(id)
}

func (st *state) newProvider() {
	st.providers.saved.Set(false)
	if st.ctrl.Dirty() {
		st.confirm(tool.ConfirmRequest{
			Title: st.m.LlmLeaveTitle(), Message: st.m.LlmDiscardSwitch(),
			ConfirmLabel: st.m.LlmLeaveConfirm(), Danger: true,
		}, st.ctrl.NewProviderDraft)
		return
	}
	st.ctrl.NewProviderDraft()
}

func setBool(s *ui.Signal[bool], v bool) {
	if s.Peek() != v {
		s.Set(v)
	}
}

func setString(s *ui.Signal[string], v string) {
	if s.Peek() != v {
		s.Set(v)
	}
}

func setSlice[T comparable](s *ui.Signal[[]T], v []T) {
	if !slices.Equal(s.Peek(), v) {
		s.Set(v)
	}
}

func trimmed(s string) string { return strings.TrimSpace(s) }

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

func setInt(s *ui.Signal[int64], v int64) {
	if s.Peek() != v {
		s.Set(v)
	}
}
