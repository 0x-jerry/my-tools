package chat

import (
	"math"
	"slices"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/llm/controller"
	"my-tools/tools/llm/locales"
	"my-tools/tools/llm/model"
)

type Props struct {
	Ctrl            *controller.Controller
	Host            tool.Host
	OnOpenProviders func()
	OnOpenWindow    func()
}

type messageSig struct {
	id              int64
	role            string
	text            *ui.Signal[string]
	reasoning       *ui.Signal[string]
	done            *ui.Signal[bool]
	last            *ui.Signal[bool]
	reasoningOpen   *ui.Signal[bool]
	reasoningManual bool
}

type state struct {
	props Props
	c     *ui.Context
	m     locales.Messages
	opts  *markdown.Options

	active    *ui.Signal[bool]
	title     *ui.Signal[string]
	meta      *ui.Signal[string]
	ids       *ui.Signal[[]int64]
	streaming *ui.Signal[bool]
	missing   *ui.Signal[string]
	errText   *ui.Signal[string]
	notice    *ui.Signal[controller.Notice]
	composer  *ui.Signal[string]
	sendMode  *ui.Signal[string]
	selection *ui.Signal[string]
	providers *ui.Signal[[]model.Provider]
	follow    *ui.Signal[bool]
	scroll    *ui.ScrollState
	chatID    int64
	editing   *ui.Signal[bool]
	editID    *ui.Signal[int64]
	editText  *ui.Signal[string]
	copiedID  *ui.Signal[int64]
	sigs      map[int64]*messageSig
}

func Body(p Props) func() {
	return func() {
		c := ui.Current()
		initial := p.Ctrl.Snapshot()
		st := &state{
			props:     p,
			c:         c,
			active:    ui.NewSignal(initial.Chat.ID != 0),
			title:     ui.NewSignal(initial.Chat.Title),
			meta:      ui.NewSignal(""),
			ids:       ui.NewSignalFunc([]int64(nil), nil),
			streaming: ui.NewSignal(initial.Streaming),
			missing:   ui.NewSignal(initial.Missing),
			errText:   ui.NewSignal(initial.Error),
			notice:    ui.NewSignal(initial.Notice),
			composer:  ui.NewSignal(initial.Composer),
			sendMode:  ui.NewSignal(p.Ctrl.Settings().SendMode),
			selection: ui.NewSignal(selectionKey(initial.Provider.ID, effectiveModel(initial))),
			providers: ui.NewSignalFunc(append([]model.Provider(nil), initial.Providers...), func(a, b []model.Provider) bool {
				return slices.EqualFunc(a, b, model.Provider.Equal)
			}),
			follow:   ui.NewSignal(true),
			scroll:   ui.NewScrollState(),
			editing:  ui.NewSignal(false),
			editID:   ui.NewSignal(int64(0)),
			editText: ui.NewSignal(""),
			copiedID: ui.NewSignal(int64(0)),
			sigs:     map[int64]*messageSig{},
		}
		opts := markdown.Options{PreserveLineBreaks: true, OnLink: func(raw string) bool {
			if p.Host != nil && p.Host.OpenExternal(raw) == nil {
				return true
			}
			return true
		}}
		st.opts = &opts

		var disposed atomic.Bool
		refresh := func() {
			if disposed.Load() {
				return
			}
			snap := p.Ctrl.Snapshot()
			sameChat := snap.Chat.ID == st.chatID
			if !sameChat {
				st.chatID = snap.Chat.ID
				setBool(st.follow, true)
				if snap.Chat.ID != 0 {
					st.scroll.ScrollTo(0, math.MaxFloat32)
				}
			}
			setBool(st.active, snap.Chat.ID != 0)
			setString(st.title, snap.Chat.Title)
			setString(st.sendMode, p.Ctrl.Settings().SendMode)
			setString(st.meta, chatMeta(snap))
			setBool(st.streaming, snap.Streaming)
			setString(st.missing, snap.Missing)
			setString(st.errText, snap.Error)
			if st.notice.Peek() != snap.Notice {
				st.notice.Set(snap.Notice)
			}
			if st.composer.Peek() != snap.Composer {
				st.composer.Set(snap.Composer)
			}
			setString(st.selection, selectionKey(snap.Provider.ID, effectiveModel(snap)))
			setProviders(st.providers, snap.Providers)
			oldIDs := map[int64]bool{}
			if sameChat {
				for _, id := range st.ids.Peek() {
					oldIDs[id] = true
				}
			}
			ids := make([]int64, 0, len(snap.Messages))
			seen := map[int64]bool{}
			sent := false
			for i, msg := range snap.Messages {
				seen[msg.ID] = true
				if sameChat && !oldIDs[msg.ID] && msg.Role == model.RoleUser {
					sent = true
				}
				sig := st.sigs[msg.ID]
				if sig == nil {
					sig = &messageSig{
						id: msg.ID, role: msg.Role,
						text: ui.NewSignal(msg.Content), reasoning: ui.NewSignal(msg.Reasoning),
						done: ui.NewSignal(true), last: ui.NewSignal(false),
						reasoningOpen: ui.NewSignal(false),
					}
					st.sigs[msg.ID] = sig
				}
				setString(sig.text, msg.Content)
				setString(sig.reasoning, msg.Reasoning)
				last := i == len(snap.Messages)-1
				setBool(sig.last, last)
				streaming := snap.Streaming && last
				setBool(sig.done, !streaming)
				if !sig.reasoningManual {
					thinking := streaming && trimmed(msg.Reasoning) != "" && trimmed(msg.Content) == ""
					setBool(sig.reasoningOpen, thinking)
				}
				ids = append(ids, msg.ID)
			}
			for id := range st.sigs {
				if !seen[id] {
					delete(st.sigs, id)
				}
			}
			if !sameIDs(st.ids.Peek(), ids) {
				st.ids.Set(ids)
			}
			if sent {
				st.scrollToBottom()
			}
		}
		unwatch := p.Ctrl.Subscribe(func() { c.Post(refresh) })
		ui.OnCleanup(func() {
			disposed.Store(true)
			unwatch()
		})
		ui.Watch(st.composer.Get, func(value, _ string) {
			if p.Ctrl.Snapshot().Composer != value {
				p.Ctrl.SetComposer(value)
			}
		})
		ui.Watch(st.scroll.Y, func(y, prev float32) {
			if st.chatID == 0 {
				return
			}
			if y+2 >= st.scroll.MaxY() {
				setBool(st.follow, true)
				return
			}
			if y < prev && st.follow.Peek() {
				setBool(st.follow, false)
			}
		})
		ui.Watch(st.scroll.MaxY, func(maxY, prev float32) {
			if maxY == prev {
				return
			}
			if st.chatID != 0 && st.follow.Peek() {
				st.scroll.ScrollTo(0, math.MaxFloat32, ui.Smooth)
			}
		})
		c.Post(refresh)

		ui.DynamicOn(components.SelectedLanguage, func(string) {
			st.m = locales.In(components.CurrentLocale())
			st.render()
		})
	}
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

func setProviders(s *ui.Signal[[]model.Provider], v []model.Provider) {
	if !slices.EqualFunc(s.Peek(), v, model.Provider.Equal) {
		s.Set(append([]model.Provider(nil), v...))
	}
}

func sameIDs(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func chatMeta(snap controller.Snapshot) string {
	if snap.Provider.ID == 0 {
		return ""
	}
	meta := snap.Provider.Name
	if model := effectiveModel(snap); model != "" {
		if meta != "" {
			meta += " · "
		}
		meta += model
	}
	return meta
}

func (st *state) render() {
	m := st.m
	components.Column(components.Layout{FillWidth: true, FillHeight: true, Grow: true, GapPX: 0}, func() {
		ui.Show(func() bool { return !st.active.Get() }, func() {
			components.Column(components.Layout{FillWidth: true, FillHeight: true, Grow: true}, func() {
				components.Spacer()
				components.EmptyState(components.EmptyStateProps{
					Icon: components.IconByName("chat"), Title: m.LlmChatSelect(), Message: m.LlmChatEmptyMessage(),
				})
				components.Spacer()
			})
		}, func() {
			st.renderHeader()
			st.renderMessages()
			st.renderNotices()
			st.renderComposer()
		})
		st.renderEdit()
	})
}

func (st *state) renderHeader() {
	m := st.m
	components.Column(components.Layout{
		FillWidth: true, PadTop: 10, PadRight: 16, PadBottom: 10, PadLeft: 16,
	}, func() {
		components.Row(components.Layout{FillWidth: true, GapPX: 10}, func() {
			components.IconBadge(components.IconByName("chat"), 30)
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

func (st *state) noticeKind() string {
	kind := st.missing.Get()
	if st.notice.Get().Kind != "" {
		kind = st.notice.Get().Kind
	}
	return kind
}

func (st *state) renderNotices() {
	m := st.m
	ui.Show(func() bool { return st.noticeKind() != "" || st.errText.Get() != "" }, func() {
		components.Column(components.Layout{
			FillWidth: true, GapPX: 8, PadRight: 18, PadBottom: 10, PadLeft: 18,
		}, func() {
			ui.Show(func() bool { return st.noticeKind() != "" }, func() {
				components.Alert(func() string { return noticeText(m, st.notice.Get(), st.noticeKind()) }, components.AlertInfo)
				ui.Show(func() bool {
					kind := st.noticeKind()
					return kind == "provider" || kind == "key"
				}, func() {
					components.Button(components.ButtonProps{
						Label:   m.LlmChatOpenProvider(),
						Variant: components.ButtonSecondary,
						OnClick: func() {
							if st.props.OnOpenProviders != nil {
								st.props.OnOpenProviders()
								return
							}
							if st.props.Host != nil {
								st.props.Host.OpenTool(controller.ToolID, func(tc tool.Controller) {
									if c, ok := tc.(*controller.Controller); ok {
										c.RequestProviders()
									}
								})
							}
						},
					})
				})
			})
			ui.Show(func() bool { return st.errText.Get() != "" }, func() {
				components.Alert(func() string { return m.LlmChatError(st.errText.Get()) }, components.AlertError)
			})
		})
	})
}

func (st *state) renderEdit() {
	m := st.m
	components.ModalDialog(components.ModalDialogProps{
		Open: st.editing, Title: func() string { return m.LlmChatEditTitle() },
		CancelLabel: m.LlmCancel(), ConfirmLabel: m.LlmSave(),
		OnConfirm: func() {
			_ = st.props.Ctrl.EditMessage(st.editID.Peek(), st.editText.Peek())
		},
		Children: func() {
			components.TextArea(components.TextAreaProps{Value: st.editText, Label: m.LlmChatEdit(), MinLines: 2, MaxLines: 12})
		},
	})
}

func noticeText(m locales.Messages, notice controller.Notice, kind string) string {
	switch kind {
	case "missing-agent":
		return m.LlmNoticeMissingAgent()
	case "invalid-agent":
		return m.LlmNoticeInvalidAgent()
	case "unknown-agent":
		return m.LlmNoticeUnknownAgent(notice.Detail)
	case "provider":
		return m.LlmChatMissingProvider()
	case "key":
		return m.LlmChatMissingKey()
	default:
		if notice.Kind == "missing-agent" {
			return m.LlmNoticeMissingAgent()
		}
		if notice.Kind == "invalid-agent" {
			return m.LlmNoticeInvalidAgent()
		}
		if notice.Kind == "unknown-agent" {
			return m.LlmNoticeUnknownAgent(notice.Detail)
		}
		return m.LlmNoticeMissingProvider()
	}
}

func (st *state) messageIndex(id int64) int {
	for i, msg := range st.props.Ctrl.Snapshot().Messages {
		if msg.ID == id {
			return i
		}
	}
	return -1
}
