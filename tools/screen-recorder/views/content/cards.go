package content

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/screen-recorder/controller"
	"my-tools/tools/screen-recorder/locales"
)

func sourceCard(m locales.Messages, ctrl *controller.Controller, state *ui.Signal[*controller.State], ready *ui.Signal[bool], kind, displayID, windowID, regionDisplayID, actionErr *ui.Signal[string]) {
	active := func() bool { return state.Get().Phase.Active() }
	components.Card(func() {
		components.Text(m.ScrSourceHeading(), components.TextHeading)
		components.Text(m.ScrSourceDescription(), components.TextMuted)
		components.Row(components.Layout{FillWidth: true, Gap: components.SpaceMedium}, func() {
			components.Select(components.SelectProps{
				Value: kind,
				Label: m.ScrSourceKindLabel(),
				Options: []components.SelectOption{
					{Value: string(controller.SourceDisplay), Label: m.ScrSourceDisplay()},
					{Value: string(controller.SourceWindow), Label: m.ScrSourceWindow()},
					{Value: string(controller.SourceRegion), Label: m.ScrSourceRegion()},
				},
			}).Disabled(active)
			ui.DynamicOn(kind.Get, func(k string) {
				switch controller.SourceKind(k) {
				case controller.SourceWindow:
					components.Select(components.SelectProps{
						Value:       windowID,
						Label:       m.ScrWindowLabel(),
						OptionsFunc: func() []components.SelectOption { return windowOptions(m, state.Get().Windows) },
						EmptyText:   m.ScrWindowEmpty(),
					}).Disabled(active)
				case controller.SourceRegion:
					components.Select(components.SelectProps{
						Value:       regionDisplayID,
						Label:       m.ScrRegionDisplayLabel(),
						OptionsFunc: func() []components.SelectOption { return displayOptions(m, state.Get().Displays) },
						Placeholder: m.ScrRegionDisplayLabel(),
						EmptyText:   m.ScrErrorSource(),
					}).Disabled(active)
				default:
					components.Select(components.SelectProps{
						Value:       displayID,
						Label:       m.ScrDisplayLabel(),
						OptionsFunc: func() []components.SelectOption { return displayOptions(m, state.Get().Displays) },
						Placeholder: m.ScrDisplayLabel(),
						EmptyText:   m.ScrErrorSource(),
					}).Disabled(active)
				}
			})
			components.Button(components.ButtonProps{
				Label:    m.ScrRefreshButton(),
				Variant:  components.ButtonSecondary,
				Disabled: func() bool { return !ready.Get() || active() },
				OnClick:  func() { ctrl.RefreshSources() },
			})
		})
		ui.Show(func() bool { return !ready.Get() }, func() {
			components.Alert(m.ScrErrorNotReady(), components.AlertError)
		})
		ui.Show(func() bool { return actionErr.Get() != "" }, func() {
			components.Alert(func() string { return actionErr.Get() }, components.AlertError)
		})
		ui.Show(func() bool { return state.Get().ErrorKind != "" }, func() {
			components.Alert(func() string {
				st := state.Get()
				return errorText(m, st.ErrorKind, st.ErrorDetail)
			}, components.AlertError)
		})
	})
}

func qualityCard(m locales.Messages, ctrl *controller.Controller, state *ui.Signal[*controller.State], frameRate *ui.Signal[string], showCursor *ui.Signal[bool], saveErr *ui.Signal[string], refresh func()) {
	active := func() bool { return state.Get().Phase.Active() }
	components.SettingRowCard(components.SettingRowCardProps{
		Title:       m.ScrFrameRateHeading(),
		Description: m.ScrNoAudio(),
		Suffix: func() {
			components.Row(components.Layout{Gap: components.SpaceLarge}, func() {
				components.Select(components.SelectProps{
					Value: frameRate,
					Label: m.ScrFrameRateLabel(),
					Options: []components.SelectOption{
						{Value: "15", Label: m.ScrFps15()},
						{Value: "30", Label: m.ScrFps30()},
						{Value: "60", Label: m.ScrFps60()},
					},
					OnChange: func() {
						rate, _ := strconv.Atoi(frameRate.Peek())
						if err := ctrl.SetFrameRate(rate); err != nil {
							components.SetSignal(saveErr, err.Error())
							refresh()
							return
						}
						components.SetSignal(saveErr, "")
					},
				}).Disabled(active)
				components.Checkbox(components.CheckboxProps{
					Checked: showCursor,
					Label:   m.ScrCursorLabel(),
					OnChange: func() {
						if err := ctrl.SetShowCursor(showCursor.Peek()); err != nil {
							components.SetSignal(saveErr, err.Error())
							refresh()
							return
						}
						components.SetSignal(saveErr, "")
					},
				}).Disabled(active)
			})
		},
		Children: func() {
			ui.Show(func() bool { return saveErr.Get() != "" }, func() {
				components.Alert(func() string { return saveErr.Get() }, components.AlertError)
			})
		},
	})
}

func controlCard(m locales.Messages, ctrl *controller.Controller, state *ui.Signal[*controller.State], ready *ui.Signal[bool], kind, displayID, windowID, regionDisplayID, actionErr *ui.Signal[string]) {
	active := func() bool { return state.Get().Phase.Active() }
	regionOpen := func() bool { return state.Get().Region.Open }
	regionMode := func() bool {
		st := state.Get()
		return controller.SourceKind(kind.Get()) == controller.SourceRegion ||
			(st.ActiveSource.Kind == controller.SourceRegion && st.Phase.Active())
	}
	components.Card(func() {
		components.Text(m.ScrControlHeading(), components.TextHeading)
		components.Text(m.ScrControlDescription(), components.TextMuted)
		ui.Show(regionMode, func() {
			components.Text(m.ScrRegionHint(), components.TextMuted)
			components.Text(m.ScrRegionSaveHint(), components.TextMuted)
			ui.Show(active, func() {
				components.Text(m.ScrRegionOpen(), components.TextStrong)
			})
			ui.Show(func() bool { return !active() && regionOpen() }, func() {
				components.Text(m.ScrRegionOpen(), components.TextMuted)
			})
			ui.Show(func() bool { return !active() && !regionOpen() }, func() {
				components.Text(m.ScrRegionClosed(), components.TextMuted)
			})
			components.Row(components.Layout{Gap: components.SpaceMedium}, func() {
				components.Button(components.ButtonProps{
					LabelFunc: func() string {
						if regionOpen() {
							return m.ScrShowRegionButton()
						}
						return m.ScrOpenRegionButton()
					},
					Variant:  components.ButtonPrimary,
					Disabled: func() bool { return !ready.Get() || active() || regionOpen() },
					OnClick: func() {
						components.SetSignal(actionErr, "")
						id, _ := strconv.ParseInt(regionDisplayID.Peek(), 10, 64)
						if err := ctrl.OpenRegion(id); err != nil {
							components.SetSignal(actionErr, m.ScrRegionOpenFailed())
						}
					},
				})
				ui.Show(regionOpen, func() {
					components.Button(components.ButtonProps{
						Label:    m.ScrResetRegionButton(),
						Variant:  components.ButtonSecondary,
						Disabled: active,
						OnClick: func() {
							components.SetSignal(actionErr, "")
							_ = ctrl.ResetRegion()
						},
					})
				})
			})
		}, func() {
			ui.Show(active, func() {
				components.Button(components.ButtonProps{
					Label:    m.ScrStop(),
					Variant:  components.ButtonDanger,
					Disabled: func() bool { return state.Get().Phase == controller.PhaseFinalizing },
					OnClick: func() {
						components.SetSignal(actionErr, "")
						if err := ctrl.Stop(); err != nil {
							components.SetSignal(actionErr, actionError(m, err))
						}
					},
				})
			}, func() {
				components.Button(components.ButtonProps{
					Label:    m.ScrStart(),
					Variant:  components.ButtonPrimary,
					Disabled: func() bool { return !ready.Get() || active() },
					OnClick: func() {
						components.SetSignal(actionErr, "")
						if err := startSelected(ctrl, kind.Peek(), displayID.Peek(), windowID.Peek()); err != nil {
							components.SetSignal(actionErr, actionError(m, err))
						}
					},
				})
			})
		})
	})
}

func outputCard(m locales.Messages, state *ui.Signal[*controller.State], folderErr *ui.Signal[string], openPath func(string) error) {
	components.Card(func() {
		components.Row(components.Layout{FillWidth: true, Between: true, Gap: components.SpaceSmall}, func() {
			components.Text(m.ScrOutputHeading(), components.TextHeading)
			components.Button(components.ButtonProps{
				Label:    m.ScrOpenFolderButton(),
				Variant:  components.ButtonSecondary,
				Disabled: func() bool { return outputFolder(*state.Get()) == "" },
				OnClick: func() {
					components.SetSignal(folderErr, "")
					if err := openOutputFolder(outputFolder(*state.Peek()), openPath); err != nil {
						components.SetSignal(folderErr, m.ScrOpenFolderFailed())
					}
				},
			})
		})
		ui.Show(func() bool { return state.Get().Output == "" }, func() {
			components.Text(m.ScrNoOutput(), components.TextMuted)
		})
		ui.Show(func() bool { return state.Get().Output != "" }, func() {
			components.Text(func() string { return state.Get().Output }, components.TextBody)
		})
		ui.Show(func() bool { return folderErr.Get() != "" }, func() {
			components.Alert(func() string { return folderErr.Get() }, components.AlertError)
		})
	})
}

func privacyCard(m locales.Messages) {
	components.Card(func() {
		components.Text(m.ScrNoAudio(), components.TextMuted)
	})
}
