package content

import (
	stdruntime "runtime"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/asr/adapter"
	"my-tools/tools/asr/controller"
	"my-tools/tools/asr/locales"
)

// Page builds the ASR tool page.
func Page(ctrl *controller.Controller, host tool.Host) func() {
	return func() {
		initial := ctrl.Snapshot()
		phase := ui.NewSignal(initial.Phase)
		notice := ui.NewSignal(initial.Notice)
		lastError := ui.NewSignal(initial.Error)
		lastText := ui.NewSignal(initial.LastText)
		copied := ui.NewSignal(false)
		hotkey := ui.NewSignal(ctrl.Settings().Hotkey)
		engine := ui.NewSignal(ctrl.Settings().Engine)
		engineError := ui.NewSignal("")
		engines := ctrl.Engines()
		actionError := ui.NewSignal(initial.ActionError)
		ready := ui.NewSignal(assetReady(ctrl, ctrl.EngineInstalled()))
		downloads := newAssetController(ctrl, actionError)
		var disposed atomic.Bool
		c := ui.Current()

		refresh := func() {
			if disposed.Load() {
				return
			}
			st := ctrl.Snapshot()
			setSignal(phase, st.Phase)
			setSignal(notice, st.Notice)
			setSignal(lastError, st.Error)
			if lastText.Peek() != st.LastText {
				lastText.Set(st.LastText)
				copied.Set(false)
			}
			setSignal(hotkey, ctrl.Settings().Hotkey)
			setSignal(actionError, st.ActionError)
			setSignal(ready, assetReady(ctrl, ctrl.EngineInstalled()))
			setSignal(engine, ctrl.Settings().Engine)
		}
		unwatch := ctrl.Subscribe(func() {
			if disposed.Load() {
				return
			}
			c.Post(refresh)
		})
		ui.OnCleanup(func() {
			disposed.Store(true)
			unwatch()
		})

		ui.DynamicOn(components.SelectedLanguage, func(string) {
			m := locales.In(components.CurrentLocale())
			components.Page(func() {
				components.PageHeader(components.PageHeaderProps{
					Title:    m.AsrTitle(),
					Subtitle: m.AsrSummary(),
					Actions: func() {
						components.Button(components.ButtonProps{
							Label:   m.AsrSettingsButton(),
							Icon:    components.SettingsIcon(),
							Variant: components.ButtonSecondary,
							OnClick: func() {
								if host != nil {
									host.OpenSettings(controller.ToolID)
								}
							},
						})
					},
				})
				components.Scroll(components.Layout{
					FillWidth: true,
					Grow:      true,
					Gap:       components.SpaceMedium,
					PadRight:  14,
				}, func() {
					engineCard(m, ctrl, engines, engine, engineError)
					statusCard(m, ctrl, phase, notice, lastError, ready)
					ui.DynamicOn(engine.Get, func(string) {
						assetCard(m, downloads, actionError)
					})
					usageCard(m, hotkey)
					lastResultCard(m, host, lastText, copied)
					ui.DynamicOn(engine.Get, func(string) {
						licenseCard(m, ctrl, host)
					})
				})
			})
		})
	}
}

func engineCard(m locales.Messages, ctrl *controller.Controller, engines []adapter.Spec, engine, engineError *ui.Signal[string]) {
	components.SettingRowCard(components.SettingRowCardProps{
		Title:       m.AsrEngineSelectHeading(),
		Description: m.AsrEngineSelectDescription(),
		Suffix: func() {
			options := make([]components.SelectOption, 0, len(engines))
			for _, spec := range engines {
				options = append(options, components.SelectOption{Value: spec.ID, Label: spec.Name})
			}
			components.Select(components.SelectProps{
				Value:   engine,
				Label:   m.AsrEngineSelectLabel(),
				Options: options,
				OnChange: func() {
					if err := ctrl.SetEngine(engine.Peek()); err != nil {
						engineError.Set(err.Error())
						setSignal(engine, ctrl.Settings().Engine)
					} else {
						engineError.Set("")
					}
				},
			})
		},
		Children: func() {
			ui.Show(func() bool { return engineError.Get() != "" }, func() {
				components.Alert(func() string { return m.AsrContentErrorDetail(engineError.Get()) }, components.AlertError)
			})
		},
	})
}

func statusCard(m locales.Messages, ctrl *controller.Controller,
	phase *ui.Signal[controller.Phase], notice, lastError *ui.Signal[string], ready *ui.Signal[bool]) {
	components.Card(func() {
		if stdruntime.GOOS != "windows" {
			components.Alert(func() string { return m.AsrContentUnsupported() }, components.AlertError)
		}
		components.Row(components.Layout{FillWidth: true, Gap: components.SpaceSmall, Between: true}, func() {
			components.Text(m.AsrContentStatusHeading(), components.TextHeading)
			ui.DynamicOn(phase.Get, func(p controller.Phase) {
				components.Badge(statusLabel(m, p), statusTone(p))
			})
		})
		ui.Show(func() bool { return phase.Get() == controller.PhaseError && lastError.Get() != "" }, func() {
			components.Alert(func() string { return m.AsrContentErrorDetail(lastError.Get()) }, components.AlertError)
		})
		ui.Show(func() bool { return notice.Get() == "target-changed" }, func() {
			components.Alert(func() string { return m.AsrContentNoticeTargetChanged() }, components.AlertInfo)
		})
		ui.Show(func() bool { return phase.Get() == controller.PhaseError && ready.Get() }, func() {
			components.Button(components.ButtonProps{
				Label:   m.AsrRetryButton(),
				Variant: components.ButtonSecondary,
				OnClick: func() { ctrl.RequestReload() },
			})
		})
	})
}

func usageCard(m locales.Messages, hotkey *ui.Signal[string]) {
	components.Card(func() {
		components.Text(m.AsrContentUsageHeading(), components.TextHeading)
		components.Text(func() string { return m.AsrContentUsageBody(hotkey.Get()) })
		components.Text(m.AsrContentUsageNote(), components.TextMuted)
	})
}

func lastResultCard(m locales.Messages, host tool.Host, lastText *ui.Signal[string], copied *ui.Signal[bool]) {
	components.Card(func() {
		components.Row(components.Layout{FillWidth: true, Gap: components.SpaceSmall, Between: true}, func() {
			components.Text(m.AsrContentLastResultHeading(), components.TextHeading)
			ui.DynamicOn(copied.Get, func(on bool) {
				label := m.AsrContentCopyButton()
				icon := components.CopyIcon()
				if on {
					label = m.AsrContentCopied()
					icon = components.CopyCheckIcon()
				}
				components.Button(components.ButtonProps{
					Label:   label,
					Variant: components.ButtonSecondary,
					Icon:    icon,
					Disabled: func() bool {
						return lastText.Get() == ""
					},
					OnClick: func() {
						if host == nil {
							return
						}
						text := lastText.Peek()
						if text == "" {
							return
						}
						if err := host.ActionCatalog().Invoke("system/copy", tool.ActionRequest{Selection: text}); err == nil {
							copied.Set(true)
						}
					},
				})
			})
		})
		ui.Show(func() bool { return lastText.Get() == "" }, func() {
			components.Text(m.AsrContentLastResultEmpty(), components.TextMuted)
		})
		ui.Show(func() bool { return lastText.Get() != "" }, func() {
			components.Text(func() string { return lastText.Get() })
		})
	})
}

func licenseCard(m locales.Messages, ctrl *controller.Controller, host tool.Host) {
	spec := ctrl.Spec()
	components.Card(func() {
		components.Text(m.AsrContentLicenseBody(spec.Name, spec.Attribution.LicenseName), components.TextMuted)
		components.Row(components.Layout{Gap: components.SpaceSmall}, func() {
			components.Button(components.ButtonProps{
				Label:   m.AsrContentSourceButton(spec.Name),
				Variant: components.ButtonGhost,
				Icon:    components.LinkIcon(),
				Disabled: func() bool {
					return host == nil
				},
				OnClick: func() {
					if host != nil {
						_ = host.OpenExternal(ctrl.Spec().Attribution.SourceURL)
					}
				},
			})
			components.Button(components.ButtonProps{
				Label:   m.AsrContentModelSourceButton(),
				Variant: components.ButtonGhost,
				Icon:    components.LinkIcon(),
				Disabled: func() bool {
					return host == nil
				},
				OnClick: func() {
					if host != nil {
						_ = host.OpenExternal(ctrl.Spec().Attribution.ModelSourceURL)
					}
				},
			})
		})
	})
}

func statusLabel(m locales.Messages, phase controller.Phase) string {
	switch phase {
	case controller.PhaseDownloading:
		return m.AsrContentStatusDownloading()
	case controller.PhaseLoading:
		return m.AsrContentStatusLoading()
	case controller.PhaseReady:
		return m.AsrContentStatusReady()
	case controller.PhaseRecording:
		return m.AsrContentStatusRecording()
	case controller.PhaseTranscribing:
		return m.AsrContentStatusTranscribing()
	case controller.PhaseInjecting:
		return m.AsrContentStatusInjecting()
	case controller.PhaseError:
		return m.AsrContentStatusError()
	default:
		return m.AsrContentStatusMissing()
	}
}

func statusTone(phase controller.Phase) components.BadgeTone {
	switch phase {
	case controller.PhaseReady, controller.PhaseRecording:
		return components.BadgeSuccess
	case controller.PhaseDownloading, controller.PhaseLoading, controller.PhaseTranscribing, controller.PhaseInjecting:
		return components.BadgeAccent
	case controller.PhaseError:
		return components.BadgeDanger
	default:
		return components.BadgeWarning
	}
}

func setSignal[T comparable](sig *ui.Signal[T], value T) {
	if sig.Peek() != value {
		sig.Set(value)
	}
}
