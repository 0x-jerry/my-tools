package page

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/llm/controller"
	"my-tools/tools/llm/locales"
	"my-tools/tools/llm/model"
)

func (st *state) renderPromptsTab() {
	m := st.m
	components.Row(components.Layout{FillWidth: true, Grow: true, GapPX: 10}, func() {
		components.SideCard(func() float32 { return sidePanelWidth }, func() {
			components.Column(components.Layout{
				FillWidth: true, Grow: true, GapPX: 10,
				PadTop: 14, PadRight: 12, PadBottom: 12, PadLeft: 12,
			}, func() {
				components.Row(components.Layout{FillWidth: true, Between: true}, func() {
					components.Text(m.LlmTabPrompts(), components.TextHeading)
					components.Button(components.ButtonProps{
						Label: m.LlmPromptNew(), Variant: components.ButtonSecondary, Icon: components.IconByName("plus"),
						OnClick: st.newPrompt,
					})
				})
				st.renderPromptList()
			})
		})
		components.CardFill(func() {
			ui.Show(st.prompts.draftOn.Get, func() {
				st.renderPromptForm()
			}, func() {
				st.renderPromptEmpty()
			})
		})
	})
}

func (st *state) renderPromptList() {
	m := st.m
	components.Scroll(components.Layout{FillWidth: true, Grow: true, GapPX: 3}, func() {
		ui.Show(func() bool { return len(st.prompts.list.Get()) == 0 }, func() {
			components.Column(components.Layout{FillWidth: true, PadTop: 28}, func() {
				components.EmptyState(components.EmptyStateProps{Icon: components.IconByName("sparkles"), Title: m.LlmPromptListEmpty()})
			})
		})
		ui.For(st.prompts.list, func(p model.Prompt) int64 { return p.ID }, func(p model.Prompt) {
			prompt := p
			index := promptIndex(st.prompts.list.Peek(), prompt.ID)
			label := prompt.Name
			if strings.TrimSpace(label) == "" {
				label = prompt.Agent
			}
			subtitle := ""
			if label != prompt.Agent {
				subtitle = prompt.Agent
			}
			icon := components.IconByName("sparkles")
			if prompt.Icon != "" && components.IconExists(prompt.Icon) {
				icon = components.IconByName(prompt.Icon)
			}
			components.ListItem(components.ListItemProps{
				Title: label, Subtitle: subtitle, Icon: icon,
				Selected: func() bool { return st.prompts.draftOn.Get() && st.prompts.draftID.Get() == prompt.ID },
				OnClick:  func() { st.selectPrompt(prompt.ID) },
				Trailing: func() {
					components.IconButton(components.IconButtonProps{
						Label: m.LlmMoveUp() + " " + prompt.Agent, Icon: components.IconByName("arrow-up"), Size: 26,
						Disabled: func() bool { return index <= 0 },
						OnClick:  func() { _ = st.ctrl.MovePrompt(prompt.ID, -1) },
					})
					components.IconButton(components.IconButtonProps{
						Label: m.LlmMoveDown() + " " + prompt.Agent, Icon: components.IconByName("arrow-down"), Size: 26,
						Disabled: func() bool { return index < 0 || index >= len(st.prompts.list.Peek())-1 },
						OnClick:  func() { _ = st.ctrl.MovePrompt(prompt.ID, 1) },
					})
				},
			})
		})
	})
}

func (st *state) renderPromptEmpty() {
	m := st.m
	ui.DynamicOn(func() bool { return len(st.prompts.list.Get()) > 0 }, func(has bool) {
		if has {
			centeredEmpty(components.IconByName("sparkles"), m.LlmPromptSelect(), m.LlmPromptSelectMessage())
			return
		}
		centeredEmpty(components.IconByName("sparkles"), m.LlmPromptListEmpty(), "")
	})
}

func promptIndex(prompts []model.Prompt, id int64) int {
	for i := range prompts {
		if prompts[i].ID == id {
			return i
		}
	}
	return -1
}

func (st *state) renderPromptForm() {
	m := st.m
	components.Column(components.Layout{FillWidth: true, FillHeight: true, Grow: true, GapPX: 0}, func() {
		components.CardHeader(func() {
			components.IconBadge(components.IconByName("sparkles"), 30)
			components.Text(m.LlmPromptEdit(), components.TextHeading)
		})
		components.Scroll(components.Layout{
			FillWidth: true, Grow: true, GapPX: 12,
			PadTop: 16, PadRight: 18, PadBottom: 16, PadLeft: 18,
		}, func() {
			components.Row(components.Layout{FillWidth: true, GapPX: 12, AlignTop: true}, func() {
				components.Column(components.Layout{Grow: true}, func() {
					components.Field(components.FieldProps{Label: m.LlmPromptName(), Children: func() {
						components.TextInput(components.TextInputProps{
							Value: st.prompts.name, Label: m.LlmPromptName(), Placeholder: m.LlmPromptNamePlaceholder(), OnChange: st.savePromptDraft,
						})
					}})
				})
				components.Column(components.Layout{Grow: true}, func() {
					components.Field(components.FieldProps{Label: m.LlmPromptAgent(), Children: func() {
						components.TextInput(components.TextInputProps{
							Value: st.prompts.agent, Label: m.LlmPromptAgent(), Placeholder: m.LlmPromptAgentPlaceholder(), OnChange: st.savePromptDraft,
						})
					}})
				})
			})
			components.FormNote(components.FormNoteProps{Text: func() string { return m.LlmPromptAgentHint() }})
			components.Field(components.FieldProps{Label: m.LlmPromptIcon(), Children: func() {
				components.IconPicker(components.IconPickerProps{
					Value: st.prompts.icon, Label: m.LlmPromptIcon(), DefaultLabel: m.LlmPromptIcon(),
					OnChange: st.savePromptDraft,
				})
			}})
			components.Field(components.FieldProps{Label: m.LlmPromptInstruction(), Children: func() {
				components.TextArea(components.TextAreaProps{
					Value: st.prompts.instruction, Label: m.LlmPromptInstruction(), Placeholder: m.LlmPromptInstructionPlaceholder(), MinLines: 5, MaxLines: 14,
					OnChange: st.savePromptDraft,
				})
			}})
			components.Field(components.FieldProps{Label: m.LlmPromptProvider(), Children: func() {
				components.Select(components.SelectProps{
					Value: st.prompts.provider, Label: m.LlmPromptProviderDefault(), FillWidth: true,
					OptionsFunc: st.providerOptions, OnChange: st.savePromptDraft,
				})
			}})
			components.Row(components.Layout{FillWidth: true, GapPX: 12, AlignTop: true}, func() {
				components.Column(components.Layout{Grow: true}, func() {
					components.Field(components.FieldProps{Label: m.LlmPromptModelOverride(), Children: func() {
						components.Select(components.SelectProps{
							Value: st.prompts.model, Label: m.LlmPromptModelOverride(), FillWidth: true,
							Placeholder: m.LlmModelSelectPlaceholder(), EmptyText: m.LlmProviderModelsEmpty(),
							OptionsFunc:    st.promptModelOptions,
							ActionLabel:    m.LlmProviderRefreshModels(),
							ActionIcon:     components.IconByName("rotate"),
							ActionDisabled: func() bool { return st.prompts.modelsBusy.Get() },
							OnAction:       st.ctrl.RefreshPromptModels,
							OnChange:       st.savePromptDraft,
							Searchable:     true,
						})
					}})
				})
				components.Column(components.Layout{Grow: true}, func() {
					components.Field(components.FieldProps{Label: m.LlmPromptThinking(), Children: func() {
						components.Select(components.SelectProps{
							Value: st.prompts.thinking, Label: m.LlmPromptThinking(), FillWidth: true,
							OptionsFunc: func() []components.SelectOption {
								return append([]components.SelectOption{{Value: "", Label: m.LlmPromptThinkingDefault()}}, thinkingOptions(m)...)
							},
							OnChange: st.savePromptDraft,
						})
					}})
				})
			})
			ui.Show(func() bool { return st.prompts.modelsBusy.Get() }, func() {
				components.Text(m.LlmProviderModelsLoading(), components.TextCaption)
			})
			ui.Show(func() bool { return st.prompts.modelsError.Get() != "" }, func() {
				components.Alert(func() string { return m.LlmProviderModelsError(st.prompts.modelsError.Get()) }, components.AlertError)
			})
			ui.Show(func() bool { return st.prompts.err.Get() != "" }, func() {
				components.Alert(func() string { return formError(m, st.prompts.err.Get()) }, components.AlertError)
			})
		})
		components.CardFooter(func() {
			ui.Show(func() bool { return st.prompts.draftID.Get() != 0 }, func() {
				components.Button(components.ButtonProps{
					Label: m.LlmDelete(), Variant: components.ButtonDanger,
					OnClick: func() {
						st.confirm(tool.ConfirmRequest{
							Title: m.LlmDeletePromptTitle(), Message: m.LlmDeletePromptMessage(),
							ConfirmLabel: m.LlmConfirmDelete(), Danger: true,
						}, func() { _ = st.ctrl.DeletePrompt(st.prompts.draftID.Peek()) })
					},
				})
			})
			components.Spacer()
			components.Button(components.ButtonProps{
				Label: m.LlmCancel(), Variant: components.ButtonGhost,
				OnClick: st.ctrl.CancelPromptDraft,
			})
			components.Button(components.ButtonProps{
				Label: m.LlmSave(), Variant: components.ButtonPrimary,
				OnClick: func() { _ = st.ctrl.SavePromptDraft() },
			})
		})
	})
}

func (st *state) savePromptDraft() {
	providerID, _ := strconv.ParseInt(st.prompts.provider.Peek(), 10, 64)
	st.ctrl.SetPromptDraft(controller.PromptDraft{
		ID: st.prompts.draftID.Peek(), Agent: st.prompts.agent.Peek(), Name: st.prompts.name.Peek(),
		Icon: st.prompts.icon.Peek(), Instruction: st.prompts.instruction.Peek(), ProviderID: providerID,
		ModelOverride: st.prompts.model.Peek(), ThinkingLevel: st.prompts.thinking.Peek(),
	})
}

func (st *state) promptModelOptions() []components.SelectOption {
	m := st.m
	current := st.prompts.model.Get()
	options := []components.SelectOption{{Value: "", Label: m.LlmPromptModelDefault()}}
	seen := false
	for _, name := range st.prompts.models.Get() {
		if name == current {
			seen = true
		}
		options = append(options, components.SelectOption{Value: name, Label: name})
	}
	if current != "" && !seen {
		options = append(options, components.SelectOption{Value: current, Label: current})
	}
	return options
}

func (st *state) providerOptions() []components.SelectOption {
	m := st.m
	options := []components.SelectOption{{Value: "0", Label: m.LlmPromptProvider()}}
	for _, p := range st.providers.list.Get() {
		options = append(options, components.SelectOption{Value: fmt.Sprintf("%d", p.ID), Label: p.Name})
	}
	return options
}

func thinkingOptions(m locales.Messages) []components.SelectOption {
	return []components.SelectOption{
		{Value: "none", Label: m.LlmThinkingNone()},
		{Value: "low", Label: m.LlmThinkingLow()},
		{Value: "medium", Label: m.LlmThinkingMedium()},
		{Value: "high", Label: m.LlmThinkingHigh()},
		{Value: "xhigh", Label: m.LlmThinkingXHigh()},
		{Value: "max", Label: m.LlmThinkingMax()},
	}
}

func formError(m locales.Messages, raw string) string {
	switch {
	case strings.Contains(raw, "agent already exists"):
		return m.LlmErrorAgentTaken()
	case strings.Contains(raw, "invalid agent"):
		return m.LlmErrorInvalidAgent()
	case strings.Contains(raw, "prompt name"):
		return m.LlmErrorPromptName()
	case strings.Contains(raw, "provider name"):
		return m.LlmErrorProviderInvalid()
	default:
		return m.LlmErrorGeneric(raw)
	}
}
