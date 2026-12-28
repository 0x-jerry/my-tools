package config

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
)

func triggerCard(st *formState, m locales.Messages) {
	components.Card(func() {
		components.Column(components.Layout{
			FillWidth: true,
			Gap:       components.SpaceMedium,
		}, func() {
			components.Column(components.Layout{
				FillWidth: true,
				Gap:       components.SpaceSmall,
			}, func() {
				components.Text(m.SelectionToolbarConfigTriggers(), components.TextHeading)
				components.Text(m.SelectionToolbarConfigTriggersDescription(), components.TextMuted)
			})
			components.Switch(components.SwitchProps{
				Checked: st.auto,
				Label:   m.SelectionToolbarConfigAutoTrigger(),
				OnChange: func() {
					st.markEdited()
					st.ctrl.SetAutoTrigger(st.auto.Peek())
				},
			})
			components.Switch(components.SwitchProps{
				Checked: st.gesture,
				Label:   m.SelectionToolbarConfigMouseGesture(),
				OnChange: func() {
					st.markEdited()
					st.ctrl.SetMouseGesture(st.gesture.Peek())
				},
			})
			components.Switch(components.SwitchProps{
				Checked: st.events,
				Label:   m.SelectionToolbarConfigSelectionEvents(),
				OnChange: func() {
					st.markEdited()
					st.ctrl.SetSelectionEvents(st.events.Peek())
				},
			})
			components.Switch(components.SwitchProps{
				Checked: st.clipboard,
				Label:   m.SelectionToolbarConfigListenClipboard(),
				OnChange: func() {
					st.markEdited()
					st.ctrl.SetListenClipboard(st.clipboard.Peek())
				},
			})
			components.Switch(components.SwitchProps{
				Checked: st.shortcutEnabled,
				Label:   m.SelectionToolbarConfigShortcutEnabled(),
				OnChange: func() {
					st.markEdited()
					st.ctrl.SetShortcutEnabled(st.shortcutEnabled.Peek())
				},
			})
			components.Field(components.FieldProps{
				Label: m.SelectionToolbarConfigShortcut(),
				Children: func() {
					components.ShortcutRecorder(components.ShortcutRecorderProps{
						Value:       st.shortcut,
						Label:       m.SelectionToolbarConfigShortcut(),
						Placeholder: m.SelectionToolbarConfigShortcutPlaceholder(),
						Disabled: func() bool {
							return !st.shortcutEnabled.Get()
						},
						OnChange: func() {
							st.markEdited()
							st.ctrl.SetShortcut(st.shortcut.Peek().Accelerator())
						},
					})
				},
			})
			components.Text(m.SelectionToolbarConfigShortcutRecordingHint(), components.TextCaption)
		})
	})
}

func previewCard(st *formState, m locales.Messages) {
	components.Card(func() {
		components.Column(components.Layout{
			FillWidth: true,
			Gap:       components.SpaceMedium,
		}, func() {
			components.Column(components.Layout{
				FillWidth: true,
				Gap:       components.SpaceSmall,
			}, func() {
				components.Text(m.SelectionToolbarConfigPreview(), components.TextHeading)
				components.Text(m.SelectionToolbarConfigPreviewHint(), components.TextMuted)
			})
			ui.DynamicOn(st.previewVersion.Get, func(int) {
				settings := st.previewValue
				enabled := make([]controller.Item, 0, len(settings.Items))
				for _, item := range settings.Items {
					if item.Enabled {
						enabled = append(enabled, item)
					}
				}
				if len(enabled) > controller.MaxItems {
					enabled = enabled[:controller.MaxItems]
				}
				components.ToolbarSurface(func() {
					if len(enabled) == 0 {
						components.ToolbarMessage(m.SelectionToolbarConfigPreviewEmpty())
						return
					}
					components.ToolbarPanel(func() {
						for i, item := range enabled {
							if i > 0 {
								components.ToolbarDivider()
							}
							var icon *ui.SVG
							glyph := ""
							if item.Icon != "" && components.IconExists(item.Icon) {
								icon = components.IconByName(item.Icon)
							} else {
								glyph = firstRune(item.Label)
							}
							components.ToolbarItem(components.ToolbarItemProps{
								Label: item.Label,
								Icon:  icon,
								Glyph: glyph,
							})
						}
					})
				})
			})
		})
	})
}

func actionsRow(st *formState, m locales.Messages) {
	components.Row(components.Layout{
		FillWidth: true,
		Gap:       components.SpaceMedium,
		Between:   true,
	}, func() {
		components.Text(func() string {
			if st.dirty.Get() {
				return m.SelectionToolbarConfigDirty()
			}
			if st.saved.Get() {
				return m.SelectionToolbarConfigSaved()
			}
			return ""
		}, components.TextMuted)
		components.Row(components.Layout{
			Gap: components.SpaceSmall,
		}, func() {
			components.Button(components.ButtonProps{
				Label:    m.SelectionToolbarConfigDiscard(),
				Variant:  components.ButtonSecondary,
				Disabled: func() bool { return !st.dirty.Get() },
				OnClick:  st.discard,
			})
			components.Button(components.ButtonProps{
				Label:    m.SelectionToolbarConfigSave(),
				Variant:  components.ButtonPrimary,
				Disabled: func() bool { return !st.dirty.Get() },
				OnClick:  st.save,
			})
		})
	})
}

func saveErrorAlert(st *formState) {
	ui.Show(func() bool { return st.saveErr.Get() != "" }, func() {
		components.Alert(func() string { return st.saveErr.Get() }, components.AlertError)
	})
}

func renderContentForm(st *formState, m locales.Messages) {
	components.Column(components.Layout{
		FillWidth: true,
		Gap:       components.SpaceMedium,
	}, func() {
		actionsRow(st, m)
		saveErrorAlert(st)
		renderItems(st, m)
		previewCard(st, m)
	})
}

func renderTriggerForm(st *formState, m locales.Messages) {
	components.Column(components.Layout{
		FillWidth: true,
		Gap:       components.SpaceMedium,
	}, func() {
		actionsRow(st, m)
		saveErrorAlert(st)
		ui.Show(func() bool { return st.shortcutErr.Get() != "" }, func() {
			components.Alert(func() string { return st.shortcutErr.Get() }, components.AlertError)
		})
		triggerCard(st, m)
	})
}

func mountForm(ctrl *controller.Controller, render func(*formState, locales.Messages)) func() {
	return func() {
		st := newState(ctrl)
		c := ui.Current()
		st.attach(func(fn func()) { c.Post(fn) })
		ui.OnCleanup(st.close)
		ui.DynamicOn(components.SelectedLanguage, func(string) {
			m := locales.In(components.CurrentLocale())
			render(st, m)
		})
	}
}

// Content builds the toolbar items and preview form for the tool page.
func Content(ctrl *controller.Controller) func() {
	return mountForm(ctrl, renderContentForm)
}

// Triggers builds the trigger configuration form for the settings page.
func Triggers(ctrl *controller.Controller) func() {
	return mountForm(ctrl, renderTriggerForm)
}
