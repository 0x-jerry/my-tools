package chat

import (
	"slices"
	"strconv"
	"strings"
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
	id        int64
	role      string
	text      *ui.Signal[string]
	reasoning *ui.Signal[string]
	done      *ui.Signal[bool]
	last      *ui.Signal[bool]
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
	selection *ui.Signal[string]
	providers *ui.Signal[[]model.Provider]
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
			selection: ui.NewSignal(selectionKey(initial.Provider.ID, effectiveModel(initial))),
			providers: ui.NewSignalFunc(append([]model.Provider(nil), initial.Providers...), func(a, b []model.Provider) bool {
				return slices.EqualFunc(a, b, model.Provider.Equal)
			}),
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
			setBool(st.active, snap.Chat.ID != 0)
			setString(st.title, snap.Chat.Title)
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
			ids := make([]int64, 0, len(snap.Messages))
			seen := map[int64]bool{}
			for i, msg := range snap.Messages {
				seen[msg.ID] = true
				sig := st.sigs[msg.ID]
				if sig == nil {
					sig = &messageSig{
						id: msg.ID, role: msg.Role,
						text: ui.NewSignal(msg.Content), reasoning: ui.NewSignal(msg.Reasoning),
						done: ui.NewSignal(true), last: ui.NewSignal(false),
					}
					st.sigs[msg.ID] = sig
				}
				setString(sig.text, msg.Content)
				setString(sig.reasoning, msg.Reasoning)
				last := i == len(snap.Messages)-1
				setBool(sig.last, last)
				setBool(sig.done, !(snap.Streaming && last))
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

func selectionKey(providerID int64, modelName string) string {
	return strconv.FormatInt(providerID, 10) + "/" + strings.TrimSpace(modelName)
}

func parseSelection(value string) (int64, string) {
	rawID, modelName, ok := strings.Cut(value, "/")
	if !ok {
		return 0, ""
	}
	providerID, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil {
		return 0, ""
	}
	return providerID, modelName
}

func effectiveModel(snap controller.Snapshot) string {
	if m := strings.TrimSpace(snap.Chat.Model); m != "" {
		return m
	}
	if m := strings.TrimSpace(snap.Prompt.ModelOverride); m != "" {
		return m
	}
	return strings.TrimSpace(snap.Provider.Model)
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

func (st *state) renderMessages() {
	m := st.m
	components.Scroll(components.Layout{
		FillWidth: true, Grow: true, GapPX: 14,
		PadTop: 16, PadRight: 18, PadBottom: 16, PadLeft: 18,
	}, func() {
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
	})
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

func (st *state) renderComposer() {
	m := st.m
	components.Column(components.Layout{FillWidth: true, PadTop: 8, PadRight: 14, PadBottom: 12, PadLeft: 14}, func() {
		components.Composer(components.ComposerProps{
			Value: st.composer, Label: m.LlmChatComposerLabel(), Placeholder: m.LlmChatComposerPlaceholder(),
			MinLines: 2, MaxLines: 8,
			OnChange: func() { st.props.Ctrl.SetComposer(st.composer.Peek()) },
			OnSubmit: func() { st.send() },
			Footer: func() {
				components.Select(components.SelectProps{
					Value: st.selection, Label: m.LlmModelSelectPlaceholder(), Placeholder: m.LlmModelSelectPlaceholder(),
					Compact: true, Plain: true,
					OptionsFunc: st.modelOptions,
					OnChange: func() {
						providerID, modelName := parseSelection(st.selection.Peek())
						_ = st.props.Ctrl.SetChatProviderModel(providerID, modelName)
					},
				})
				ui.Show(st.streaming.Get, func() {
					components.Button(components.ButtonProps{
						Label: m.LlmChatStop(), Variant: components.ButtonSecondary,
						OnClick: func() { st.props.Ctrl.Stop() },
					})
				}, func() {
					components.Button(components.ButtonProps{
						Label: m.LlmChatSend(), Variant: components.ButtonPrimary,
						Disabled: func() bool { return strings.TrimSpace(st.composer.Get()) == "" },
						OnClick:  func() { st.send() },
					})
				})
			},
		})
	})
}

func (st *state) modelOptions() []components.SelectOption {
	options := []components.SelectOption{}
	seen := map[string]bool{}
	add := func(providerID int64, providerName, modelName string) {
		modelName = strings.TrimSpace(modelName)
		key := selectionKey(providerID, modelName)
		if providerID == 0 || modelName == "" || seen[key] {
			return
		}
		seen[key] = true
		options = append(options, components.SelectOption{Value: key, Label: providerName + "/" + modelName})
	}
	providers := st.providers.Get()
	for _, p := range providers {
		add(p.ID, p.Name, p.Model)
		for _, name := range p.Models {
			add(p.ID, p.Name, name)
		}
	}
	providerID, modelName := parseSelection(st.selection.Get())
	for _, p := range providers {
		if p.ID == providerID {
			add(p.ID, p.Name, modelName)
			break
		}
	}
	return options
}

func (st *state) send() {
	if strings.TrimSpace(st.composer.Peek()) == "" || st.streaming.Peek() {
		return
	}
	_ = st.props.Ctrl.Send(st.composer.Peek())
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
