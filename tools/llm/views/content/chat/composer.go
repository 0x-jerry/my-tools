package chat

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/llm/controller"
)

func (st *state) renderComposer() {
	m := st.m
	components.Column(components.Layout{FillWidth: true, PadTop: 8, PadRight: 14, PadBottom: 12, PadLeft: 14}, func() {
		components.Composer(components.ComposerProps{
			Value: st.composer, Label: m.LlmChatComposerLabel(),
			Placeholder: func() string {
				if st.sendMode.Get() == controller.SendModeAltEnter {
					return st.m.LlmChatComposerPlaceholderAltEnter()
				}
				return st.m.LlmChatComposerPlaceholderEnter()
			},
			MinLines: 2, MaxLines: 8,
			OnChange: func() { st.props.Ctrl.SetComposer(st.composer.Peek()) },
			OnKey:    st.handleComposerKey,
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
					components.IconButton(components.IconButtonProps{
						Label: m.LlmChatStop(), Icon: components.IconByName("stop"),
						Size: 30, Plain: true,
						OnClick: func() { st.props.Ctrl.Stop() },
					})
				}, func() {
					components.IconButton(components.IconButtonProps{
						Label: m.LlmChatSend(), Icon: components.IconByName("send"),
						Size: 30, Plain: true,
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
	st.scrollToBottom()
	_ = st.props.Ctrl.Send(st.composer.Peek())
}

func (st *state) handleComposerKey(k ui.TextKey) bool {
	if k.Key != ui.KeyEnter || st.streaming.Peek() {
		return false
	}
	mode := st.sendMode.Peek()
	if mode == controller.SendModeAltEnter {
		if k.Mods != ui.Alt {
			return false
		}
	} else if k.Mods != 0 {
		return false
	}
	text := k.Text()
	if strings.TrimSpace(text) == "" {
		return true
	}
	st.scrollToBottom()
	_ = st.props.Ctrl.Send(text)
	k.SetText("")
	return true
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
