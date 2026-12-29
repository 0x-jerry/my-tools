package page

import (
	"fmt"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/llm/controller"
	"my-tools/tools/llm/locales"
	"my-tools/tools/llm/model"
	"my-tools/tools/llm/views/chat"
)

type state struct {
	ctrl *controller.Controller
	host tool.Host
	c    *ui.Context
	m    locales.Messages

	tab       *ui.Signal[string]
	chats     *ui.Signal[[]model.Chat]
	chatsRev  *ui.Signal[int]
	prompts   *ui.Signal[[]model.Prompt]
	providers *ui.Signal[[]model.Provider]
	active    *ui.Signal[model.Chat]
	notice    *ui.Signal[controller.Notice]
	search    *ui.Signal[string]

	promptDraftKey string
	promptDraftOn  *ui.Signal[bool]
	promptDraftID  *ui.Signal[int64]
	pAgent         *ui.Signal[string]
	pName          *ui.Signal[string]
	pIcon          *ui.Signal[string]
	pInstruction   *ui.Signal[string]
	pProvider      *ui.Signal[string]
	pModel         *ui.Signal[string]
	pThinking      *ui.Signal[string]
	pError         *ui.Signal[string]

	providerDraftKey string
	providerDraftOn  *ui.Signal[bool]
	providerDraftID  *ui.Signal[int64]
	vName            *ui.Signal[string]
	vBase            *ui.Signal[string]
	vKey             *ui.Signal[string]
	vKeyVisible      *ui.Signal[bool]
	vModel           *ui.Signal[string]
	vThinking        *ui.Signal[string]
	vError           *ui.Signal[string]
	models           *ui.Signal[[]string]
	modelsBusy       *ui.Signal[bool]
	modelsError      *ui.Signal[string]

	renaming  *ui.Signal[bool]
	renameID  *ui.Signal[int64]
	renameTxt *ui.Signal[string]

	mainChatID int64
	lastNav    int
}

func Page(ctrl *controller.Controller, host tool.Host) func() {
	return func() {
		c := ui.Current()
		initial := ctrl.Snapshot()
		st := &state{
			ctrl: ctrl, host: host, c: c,
			tab:            ui.NewSignal(string(controller.PageChats)),
			chats:          ui.NewSignalFunc(initial.Chats, slices.Equal),
			chatsRev:       ui.NewSignal(0),
			prompts:        ui.NewSignalFunc(initial.Prompts, slices.Equal),
			providers:      ui.NewSignalFunc(initial.Providers, slices.Equal),
			active:         ui.NewSignal(initial.Chat),
			notice:         ui.NewSignal(initial.Notice),
			search:         ui.NewSignal(""),
			promptDraftOn:  ui.NewSignal(false),
			promptDraftKey: "none",
			promptDraftID:  ui.NewSignal(int64(0)),
			pAgent:         ui.NewSignal(""), pName: ui.NewSignal(""), pIcon: ui.NewSignal(""),
			pInstruction: ui.NewSignal(""), pProvider: ui.NewSignal(""), pModel: ui.NewSignal(""),
			pThinking: ui.NewSignal(""), pError: ui.NewSignal(""),
			providerDraftOn:  ui.NewSignal(false),
			providerDraftKey: "none",
			providerDraftID:  ui.NewSignal(int64(0)),
			vName:            ui.NewSignal(""), vBase: ui.NewSignal(""), vKey: ui.NewSignal(""),
			vKeyVisible: ui.NewSignal(false), vModel: ui.NewSignal(""), vThinking: ui.NewSignal(""),
			vError:     ui.NewSignal(""),
			models:     ui.NewSignalFunc(initial.Models, slices.Equal),
			modelsBusy: ui.NewSignal(initial.ModelsBusy), modelsError: ui.NewSignal(initial.ModelsError),
			renaming: ui.NewSignal(false), renameID: ui.NewSignal(int64(0)), renameTxt: ui.NewSignal(""),
		}
		var disposed atomic.Bool
		refresh := func() {
			if disposed.Load() {
				return
			}
			snap := ctrl.Snapshot()
			if !slices.Equal(st.chats.Peek(), snap.Chats) {
				st.chats.Set(snap.Chats)
				st.chatsRev.Set(st.chatsRev.Peek() + 1)
			}
			setSlice(st.prompts, snap.Prompts)
			setSlice(st.providers, snap.Providers)
			if st.active.Peek() != snap.Chat {
				st.active.Set(snap.Chat)
			}
			if st.notice.Peek() != snap.Notice {
				st.notice.Set(snap.Notice)
			}
			setSlice(st.models, snap.Models)
			setBool(st.modelsBusy, snap.ModelsBusy)
			setString(st.modelsError, snap.ModelsError)
			st.syncPromptDraft(snap)
			st.syncProviderDraft(snap)
			st.applyNav(snap)
			st.syncMainChat()
		}
		unwatch := ctrl.Subscribe(func() { c.Post(refresh) })
		ui.OnCleanup(func() {
			disposed.Store(true)
			unwatch()
			if st.mainChatID != 0 {
				st.ctrl.ClearMainChat(st.mainChatID)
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
	if snap.Nav.Revision == st.lastNav {
		return
	}
	st.lastNav = snap.Nav.Revision
	if snap.Nav.Page != "" {
		st.tab.Set(string(snap.Nav.Page))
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
	if key != st.promptDraftKey {
		st.promptDraftKey = key
		if d == nil {
			setBool(st.promptDraftOn, false)
			setInt(st.promptDraftID, 0)
		} else {
			setBool(st.promptDraftOn, true)
			setInt(st.promptDraftID, d.ID)
			st.pAgent.Set(d.Agent)
			st.pName.Set(d.Name)
			st.pIcon.Set(d.Icon)
			st.pInstruction.Set(d.Instruction)
			st.pProvider.Set(fmt.Sprintf("%d", d.ProviderID))
			st.pModel.Set(d.ModelOverride)
			st.pThinking.Set(d.ThinkingLevel)
		}
	}
	setString(st.pError, snap.PromptError)
}

func (st *state) syncProviderDraft(snap controller.Snapshot) {
	d := snap.ProviderDraft
	key := "none"
	if d != nil {
		key = fmt.Sprintf("%d", d.ID)
	}
	if key != st.providerDraftKey {
		st.providerDraftKey = key
		if d == nil {
			setBool(st.providerDraftOn, false)
			setInt(st.providerDraftID, 0)
		} else {
			setBool(st.providerDraftOn, true)
			setInt(st.providerDraftID, d.ID)
			st.vName.Set(d.Name)
			st.vBase.Set(d.BaseURL)
			st.vKey.Set(d.APIKey)
			st.vModel.Set(d.Model)
			st.vThinking.Set(d.ThinkingLevel)
		}
	}
	setString(st.vError, snap.ProviderError)
}

func (st *state) render() {
	m := st.m
	components.Page(func() {
		components.Column(components.Layout{FillWidth: true, FillHeight: true, Grow: true, GapPX: 10}, func() {
			components.PageHeader(components.PageHeaderProps{
				Title: m.LlmTitle(), Subtitle: m.LlmSummary(),
				Actions: func() {
					components.Segmented(components.SegmentedProps{
						Value: st.tab, Label: m.LlmTitle(),
						Options: []components.SegmentedOption{
							{Value: string(controller.PageChats), Label: m.LlmTabChats()},
							{Value: string(controller.PagePrompts), Label: m.LlmTabPrompts()},
							{Value: string(controller.PageProviders), Label: m.LlmTabProviders()},
						},
					})
				},
			})
			ui.Show(func() bool { return noticeText(m, st.notice.Get()) != "" }, func() {
				components.Alert(func() string { return noticeText(m, st.notice.Get()) }, components.AlertInfo)
			})
			ui.DynamicOn(st.tab.Get, func(tab string) {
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

func (st *state) renderRenameModal() {
	m := st.m
	components.ModalDialog(components.ModalDialogProps{
		Open: st.renaming, Title: func() string { return m.LlmChatRenameTitle() },
		CancelLabel: m.LlmCancel(), ConfirmLabel: m.LlmChatRename(),
		OnConfirm: func() {
			_ = st.ctrl.RenameChat(st.renameID.Peek(), st.renameTxt.Peek())
		},
		Children: func() {
			components.TextInput(components.TextInputProps{Value: st.renameTxt, Label: m.LlmChatRenameLabel()})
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
		OnOpenProviders: func() { st.tab.Set(string(controller.PageProviders)) },
	})
}

func (st *state) syncMainChat() {
	want := int64(0)
	if st.tab.Peek() == string(controller.PageChats) {
		want = st.ctrl.Snapshot().Chat.ID
	}
	if want == st.mainChatID {
		return
	}
	if st.mainChatID != 0 {
		st.ctrl.ClearMainChat(st.mainChatID)
	}
	if want != 0 {
		st.ctrl.SetMainChat(want)
	}
	st.mainChatID = want
}

func setInt(s *ui.Signal[int64], v int64) {
	if s.Peek() != v {
		s.Set(v)
	}
}
