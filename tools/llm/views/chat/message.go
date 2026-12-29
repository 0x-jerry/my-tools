package chat

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/llm/model"
)

func (st *state) renderMessage(id int64) {
	sig := st.sigs[id]
	if sig == nil {
		return
	}
	role := components.ChatRoleAssistant
	if sig.role == model.RoleUser {
		role = components.ChatRoleUser
	}
	components.Column(components.Layout{FillWidth: true, GapPX: 6}, func() {
		components.ChatBubble(components.ChatBubbleProps{Role: role, Children: func() {
			if sig.role == model.RoleUser {
				markdown.View(sig.text, st.opts)
				return
			}
			ui.Show(func() bool { return sig.reasoning.Get() != "" }, func() {
				st.renderReasoning(sig)
			})
			ui.Show(sig.done.Get, func() {
				markdown.View(sig.text, st.opts)
			}, func() {
				markdown.Stream(sig.text, sig.done, st.opts)
			})
		}})
		if sig.role == model.RoleUser {
			components.Row(components.Layout{FillWidth: true}, func() {
				components.Spacer()
				st.renderMessageActions(sig)
			})
			return
		}
		st.renderMessageActions(sig)
	})
}

func (st *state) renderReasoning(sig *messageSig) {
	m := st.m
	open := ui.NewSignal(false)
	components.Column(components.Layout{FillWidth: true, GapPX: 4}, func() {
		components.Button(components.ButtonProps{
			Label: m.LlmChatThought(), Variant: components.ButtonGhost,
			Icon: components.IconByName("sparkles"), AlignLeft: true,
			OnClick: func() { open.Set(!open.Peek()) },
		})
		ui.Show(open.Get, func() {
			components.Panel(func() {
				markdown.View(sig.reasoning, st.opts)
			})
		})
	})
}

func (st *state) renderMessageActions(sig *messageSig) {
	m := st.m
	components.Row(components.Layout{GapPX: 2}, func() {
		ui.DynamicOn(st.copiedID.Get, func(copied int64) {
			label := fmt.Sprintf("%s %d", m.LlmChatCopy(), sig.id)
			icon := components.IconByName("copy")
			if copied == sig.id {
				label = fmt.Sprintf("%s %d", m.LlmChatCopied(), sig.id)
				icon = components.IconByName("check")
			}
			components.IconButton(components.IconButtonProps{
				Label: label, Icon: icon, Size: 28,
				OnClick: func() { st.copyMessage(sig) },
			})
		})
		ui.Show(func() bool { return sig.role == model.RoleUser && !st.streaming.Get() }, func() {
			components.IconButton(components.IconButtonProps{
				Label: fmt.Sprintf("%s %d", m.LlmChatEdit(), sig.id),
				Icon:  components.IconByName("square-pen"), Size: 28,
				OnClick: func() {
					st.editID.Set(sig.id)
					st.editText.Set(sig.text.Peek())
					st.editing.Set(true)
				},
			})
		})
		ui.Show(func() bool { return sig.role == model.RoleAssistant && sig.last.Get() && !st.streaming.Get() }, func() {
			components.IconButton(components.IconButtonProps{
				Label: fmt.Sprintf("%s %d", m.LlmChatRegenerate(), sig.id),
				Icon:  components.IconByName("rotate"), Size: 28,
				OnClick: func() {
					if idx := st.messageIndex(sig.id); idx >= 0 {
						_ = st.props.Ctrl.Regenerate(idx)
					}
				},
			})
		})
	})
}

func (st *state) copyMessage(sig *messageSig) {
	text := sig.text.Peek()
	if st.props.Host != nil {
		if catalog := st.props.Host.ActionCatalog(); catalog != nil {
			_ = catalog.Invoke("system/copy", tool.ActionRequest{Selection: text})
		}
	}
	st.copiedID.Set(sig.id)
	c := st.c
	time.AfterFunc(2*time.Second, func() {
		c.Post(func() {
			if st.copiedID.Peek() == sig.id {
				st.copiedID.Set(0)
			}
		})
	})
}

func trimmed(s string) string { return strings.TrimSpace(s) }
