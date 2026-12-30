package content

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/llm/controller"
	"my-tools/tools/llm/model"
)

func (st *state) renderProvidersTab() {
	m := st.m
	components.Row(components.Layout{FillWidth: true, Grow: true, GapPX: 10}, func() {
		components.SideCard(func() float32 { return sidePanelWidth }, func() {
			components.Column(components.Layout{
				FillWidth: true, Grow: true, GapPX: 10,
				PadTop: 14, PadBottom: 12,
			}, func() {
				components.Row(components.Layout{FillWidth: true, Between: true, PadLeft: 12, PadRight: 12}, func() {
					components.Text(m.LlmTabProviders(), components.TextHeading)
					components.Button(components.ButtonProps{
						Label: m.LlmProviderNew(), Variant: components.ButtonSecondary, Icon: components.IconByName("plus"),
						OnClick: st.newProvider,
					})
				})
				st.renderProviderList()
			})
		})
		components.CardFill(func() {
			ui.Show(st.providers.draftOn.Get, func() {
				st.renderProviderForm()
			}, func() {
				st.renderProviderEmpty()
			})
		})
	})
}

func (st *state) renderProviderList() {
	m := st.m
	components.Scroll(components.Layout{FillWidth: true, Grow: true, GapPX: 3, PadLeft: 12, PadRight: 12}, func() {
		ui.Show(func() bool { return len(st.providers.list.Get()) == 0 }, func() {
			components.Column(components.Layout{FillWidth: true, PadTop: 28}, func() {
				components.EmptyState(components.EmptyStateProps{Icon: components.IconByName("settings"), Title: m.LlmProviderListEmpty()})
			})
		})
		ui.For(st.providers.list, func(p model.Provider) int64 { return p.ID }, func(p model.Provider) {
			provider := p
			subtitle := provider.Model
			if strings.TrimSpace(subtitle) == "" {
				subtitle = provider.BaseURL
			}
			components.ListItem(components.ListItemProps{
				Title: provider.Name, Subtitle: subtitle, Icon: components.IconByName("settings"),
				Selected:        func() bool { return st.providers.draftOn.Get() && st.providers.draftID.Get() == provider.ID },
				OnClick:         func() { st.selectProvider(provider.ID) },
				TrailingOnHover: true,
				Trailing: func() {
					components.IconButton(components.IconButtonProps{
						Label: m.LlmDelete() + " " + provider.Name, Icon: components.IconByName("trash"), Size: 26,
						OnClick: func() {
							st.confirm(tool.ConfirmRequest{
								Title: m.LlmDeleteProviderTitle(), Message: m.LlmDeleteProviderMessage(),
								ConfirmLabel: m.LlmConfirmDelete(), Danger: true,
							}, func() { _ = st.ctrl.DeleteProvider(provider.ID) })
						},
					})
				},
			})
		})
	})
}

func (st *state) renderProviderEmpty() {
	m := st.m
	ui.DynamicOn(func() bool { return len(st.providers.list.Get()) > 0 }, func(has bool) {
		if has {
			centeredEmpty(components.IconByName("settings"), m.LlmProviderSelect(), m.LlmProviderSelectMessage())
			return
		}
		centeredEmpty(components.IconByName("settings"), m.LlmProviderListEmpty(), "")
	})
}

func (st *state) renderProviderForm() {
	m := st.m
	components.Column(components.Layout{FillWidth: true, FillHeight: true, Grow: true, GapPX: 0}, func() {
		components.CardHeader(func() {
			components.Icon(components.IconByName("settings"), 30)
			components.Text(m.LlmProviderEdit(), components.TextHeading)
		})
		components.Scroll(components.Layout{
			FillWidth: true, Grow: true, GapPX: 12,
			PadTop: 16, PadRight: 18, PadBottom: 16, PadLeft: 18,
		}, func() {
			components.Field(components.FieldProps{Label: m.LlmProviderName(), Children: func() {
				components.TextInput(components.TextInputProps{
					Value: st.providers.name, Label: m.LlmProviderName(), Placeholder: m.LlmProviderNamePlaceholder(), OnChange: st.saveProviderDraft,
				})
			}})
			components.Field(components.FieldProps{Label: m.LlmProviderBaseURL(), Children: func() {
				components.TextInput(components.TextInputProps{
					Value: st.providers.base, Label: m.LlmProviderBaseURL(), Placeholder: m.LlmProviderBaseURLPlaceholder(), OnChange: st.saveProviderDraft,
				})
			}})
			components.Field(components.FieldProps{Label: m.LlmProviderAPIKey(), Children: func() {
				components.SecretInput(components.SecretInputProps{
					Value: st.providers.key, Visible: st.providers.keyVisible, Label: m.LlmProviderAPIKey(),
					Placeholder: m.LlmProviderAPIKeyPlaceholder(),
					ToggleLabel: m.LlmProviderAPIKeyToggle(), OnChange: st.saveProviderDraft,
				})
			}})
			components.Row(components.Layout{FillWidth: true, GapPX: 12, AlignTop: true}, func() {
				components.Column(components.Layout{Grow: true}, func() {
					components.Field(components.FieldProps{Label: m.LlmProviderModel(), Children: func() {
						components.Select(components.SelectProps{
							Value: st.providers.model, Label: m.LlmProviderModel(), FillWidth: true,
							Placeholder: m.LlmModelSelectPlaceholder(), EmptyText: m.LlmProviderModelsEmpty(),
							OptionsFunc:    st.providerModelOptions,
							ActionLabel:    m.LlmProviderRefreshModels(),
							ActionIcon:     components.IconByName("rotate"),
							ActionDisabled: func() bool { return st.providers.modelsBusy.Get() },
							OnAction:       st.ctrl.RefreshModels,
							OnChange:       st.saveProviderDraft,
							Searchable:     true,
						})
					}})
				})
				components.Column(components.Layout{Grow: true}, func() {
					components.Field(components.FieldProps{Label: m.LlmProviderThinking(), Children: func() {
						components.Select(components.SelectProps{
							Value: st.providers.thinking, Label: m.LlmProviderThinking(), FillWidth: true,
							OptionsFunc: func() []components.SelectOption {
								return append([]components.SelectOption{{Value: "", Label: m.LlmPromptThinkingDefault()}}, thinkingOptions(m)...)
							},
							OnChange: st.saveProviderDraft,
						})
					}})
				})
			})
			ui.Show(func() bool { return st.providers.modelsBusy.Get() }, func() {
				components.Text(m.LlmProviderModelsLoading(), components.TextCaption)
			})
			ui.Show(func() bool { return st.providers.modelsError.Get() != "" }, func() {
				components.Alert(func() string { return m.LlmProviderModelsError(st.providers.modelsError.Get()) }, components.AlertError)
			})
			ui.Show(func() bool { return st.providers.err.Get() != "" }, func() {
				components.Alert(func() string { return formError(m, st.providers.err.Get()) }, components.AlertError)
			})
		})
		components.CardFooter(func() {
			ui.Show(st.providers.saved.Get, func() {
				components.Row(components.Layout{}, func() {
					components.Badge(m.LlmSaved(), components.BadgeSuccess)
				})
			})
			components.Spacer()
			components.Button(components.ButtonProps{
				Label: m.LlmCancel(), Variant: components.ButtonGhost,
				OnClick: func() {
					st.providers.saved.Set(false)
					st.ctrl.CancelProviderDraft()
				},
			})
			components.Button(components.ButtonProps{
				Label: m.LlmSave(), Variant: components.ButtonPrimary,
				OnClick: func() {
					if err := st.ctrl.SaveProviderDraft(); err != nil {
						st.providers.saved.Set(false)
						return
					}
					st.flashSaved(st.providers.saved, &st.providers.savedSeq)
				},
			})
		})
	})
}

func (st *state) saveProviderDraft() {
	st.providers.saved.Set(false)
	st.ctrl.SetProviderDraft(controller.ProviderDraft{
		ID: st.providers.draftID.Peek(), Name: st.providers.name.Peek(), BaseURL: st.providers.base.Peek(),
		APIKey: st.providers.key.Peek(), Model: st.providers.model.Peek(), ThinkingLevel: st.providers.thinking.Peek(),
	})
}

func (st *state) providerModelOptions() []components.SelectOption {
	current := st.providers.model.Get()
	options := []components.SelectOption{}
	seen := false
	for _, name := range st.providers.models.Get() {
		if name == current {
			seen = true
		}
		options = append(options, components.SelectOption{Value: name, Label: name})
	}
	if current != "" && !seen {
		options = append([]components.SelectOption{{Value: current, Label: current}}, options...)
	}
	return options
}
