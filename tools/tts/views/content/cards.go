package content

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/tts/controller"
	"my-tools/tools/tts/locales"
)

func engineCard(m locales.Messages, ctrl *controller.Controller, host tool.Host, s *signals) {
	ui.DynamicOn(s.total.Get, func(total int64) {
		components.SettingRowCard(components.SettingRowCardProps{
			Title:       m.TtsEngineHeading(),
			Description: m.TtsEngineDescription(mb(total)),
			Suffix: func() {
				ui.Show(func() bool { return s.installing.Get() }, func() {
					components.Badge(func() string {
						return m.TtsInstallingBadge(percent(s.downloaded.Get(), s.total.Get()))
					}, components.BadgeAccent)
				})
				ui.Show(func() bool { return !s.installing.Get() && s.installed.Get() }, func() {
					components.Badge(m.TtsInstalledBadge(), components.BadgeSuccess)
				})
				ui.Show(func() bool { return !s.installing.Get() && !s.installed.Get() }, func() {
					components.Badge(m.TtsMissingBadge(), components.BadgeWarning)
				})
				ui.Show(func() bool { return s.installing.Get() }, func() {
					components.Button(components.ButtonProps{
						Label:   m.TtsCancelButton(),
						Variant: components.ButtonSecondary,
						OnClick: func() { ctrl.CancelInstall() },
					})
				})
				ui.Show(func() bool { return !s.installing.Get() && s.installed.Get() }, func() {
					components.Button(components.ButtonProps{
						Label:    m.TtsDeleteButton(),
						Variant:  components.ButtonSecondary,
						Icon:     components.IconByName("trash"),
						Disabled: func() bool { return busy(s.phase.Get()) },
						OnClick: func() {
							if host == nil {
								return
							}
							host.Confirm(tool.ConfirmRequest{
								Title:        m.TtsDeleteTitle(),
								Message:      m.TtsDeleteMessage(),
								ConfirmLabel: m.TtsDeleteConfirm(),
								Danger:       true,
							}, func() {
								if err := ctrl.Delete(); err != nil {
									s.notice.Set(localError(m, err))
								}
							})
						},
					})
				})
				ui.Show(func() bool { return !s.installing.Get() && !s.installed.Get() }, func() {
					components.Button(components.ButtonProps{
						Label:    m.TtsDownloadButton(),
						Variant:  components.ButtonPrimary,
						Icon:     components.IconByName("arrow_down"),
						Disabled: func() bool { return busy(s.phase.Get()) },
						OnClick: func() {
							if err := ctrl.StartInstall(); err != nil {
								s.notice.Set(localError(m, err))
							} else {
								s.notice.Set("")
							}
						},
					})
				})
			},
			Children: func() {
				ui.Show(func() bool { return s.installing.Get() }, func() {
					components.Text(func() string {
						return m.TtsInstallingStatus() + " " + m.TtsDownloading(mb(s.downloaded.Get()), mb(s.total.Get()))
					}, components.TextMuted)
				})
			},
		})
	})
}

func synthesisCard(m locales.Messages, ctrl *controller.Controller, s *signals) {
	components.Card(func() {
		components.Row(components.Layout{FillWidth: true, Gap: components.SpaceSmall, Between: true}, func() {
			components.Text(m.TtsSynthesisHeading(), components.TextHeading)
			ui.DynamicOn(s.phase.Get, func(p controller.Phase) {
				components.Badge(statusLabel(m, p), statusTone(p))
			})
		})
		components.TextArea(components.TextAreaProps{
			Value:       s.input,
			Label:       m.TtsTextLabel(),
			Placeholder: m.TtsTextPlaceholder(),
			MinLines:    4,
			MaxLines:    10,
			Disabled:    func() bool { return s.phase.Get() == controller.PhaseSynthesizing },
		})
		components.Row(components.Layout{FillWidth: true, Gap: components.SpaceMedium}, func() {
			components.Select(components.SelectProps{
				Value: s.voice,
				Label: m.TtsVoiceLabel(),
				OptionsFunc: func() []components.SelectOption {
					out := make([]components.SelectOption, 0, len(s.voices))
					for _, v := range s.voices {
						out = append(out, components.SelectOption{Value: v.ID, Label: voiceLabel(m, v.ID)})
					}
					return out
				},
				OnChange: func() {
					if err := ctrl.SetVoice(s.voice.Peek()); err != nil {
						s.notice.Set(localError(m, err))
					} else {
						s.notice.Set("")
					}
				},
			}).Disabled(func() bool { return s.phase.Get() == controller.PhaseSynthesizing })
			components.Select(components.SelectProps{
				Value: s.speed,
				Label: m.TtsSpeedLabel(),
				Options: []components.SelectOption{
					{Value: "0.75", Label: m.TtsSpeed075()},
					{Value: "1", Label: m.TtsSpeed1()},
					{Value: "1.25", Label: m.TtsSpeed125()},
					{Value: "1.5", Label: m.TtsSpeed15()},
				},
				OnChange: func() {
					speed, err := strconv.ParseFloat(s.speed.Peek(), 64)
					if err == nil {
						err = ctrl.SetSpeed(speed)
					}
					if err != nil {
						s.notice.Set(localError(m, err))
					} else {
						s.notice.Set("")
					}
				},
			}).Disabled(func() bool { return s.phase.Get() == controller.PhaseSynthesizing })
		})
		components.Row(components.Layout{FillWidth: true, Gap: components.SpaceSmall}, func() {
			components.Button(components.ButtonProps{
				Label:   m.TtsSynthesizeButton(),
				Variant: components.ButtonPrimary,
				Icon:    components.IconByName("volume"),
				Disabled: func() bool {
					return s.input.Get() == "" || !s.installed.Get() || s.installing.Get() || s.phase.Get() == controller.PhaseSynthesizing
				},
				OnClick: func() {
					if err := ctrl.Synthesize(s.input.Peek()); err != nil {
						s.notice.Set(localError(m, err))
					} else {
						s.notice.Set("")
					}
				},
			})
			components.Button(components.ButtonProps{
				Label:    m.TtsStopButton(),
				Variant:  components.ButtonSecondary,
				Icon:     components.IconByName("stop"),
				Disabled: func() bool { return s.phase.Get() != controller.PhasePlaying },
				OnClick:  func() { ctrl.StopPlayback() },
			})
		})
		ui.Show(func() bool { return s.notice.Get() != "" }, func() {
			components.Alert(func() string { return s.notice.Get() }, components.AlertError)
		})
		ui.Show(func() bool {
			return s.errorDetail.Get() != "" && s.phase.Get() == controller.PhaseFailed
		}, func() {
			components.Alert(func() string {
				return errorText(m, s.errorKind.Get(), s.errorDetail.Get())
			}, components.AlertError)
		})
	})
}

func licenseCard(m locales.Messages, host tool.Host) {
	components.Card(func() {
		components.Text(m.TtsLicenseBody(), components.TextMuted)
		components.Row(components.Layout{Gap: components.SpaceSmall}, func() {
			components.Button(components.ButtonProps{
				Label:   m.TtsSourceLink(),
				Variant: components.ButtonSecondary,
				Icon:    components.IconByName("external_link"),
				OnClick: func() {
					if host != nil {
						_ = host.OpenExternal(sourceURL)
					}
				},
			})
			components.Button(components.ButtonProps{
				Label:   m.TtsModelLink(),
				Variant: components.ButtonSecondary,
				Icon:    components.IconByName("external_link"),
				OnClick: func() {
					if host != nil {
						_ = host.OpenExternal(modelURL)
					}
				},
			})
		})
	})
}

func busy(phase controller.Phase) bool {
	return phase == controller.PhaseSynthesizing || phase == controller.PhasePlaying
}

func statusLabel(m locales.Messages, phase controller.Phase) string {
	switch phase {
	case controller.PhaseInstalling:
		return m.TtsStatusInstalling()
	case controller.PhaseSynthesizing:
		return m.TtsStatusSynthesizing()
	case controller.PhasePlaying:
		return m.TtsStatusPlaying()
	case controller.PhaseFailed:
		return m.TtsStatusFailed()
	default:
		return m.TtsStatusIdle()
	}
}

func statusTone(phase controller.Phase) components.BadgeTone {
	switch phase {
	case controller.PhaseInstalling, controller.PhaseSynthesizing:
		return components.BadgeAccent
	case controller.PhasePlaying:
		return components.BadgeSuccess
	case controller.PhaseFailed:
		return components.BadgeDanger
	default:
		return components.BadgeNeutral
	}
}

func voiceLabel(m locales.Messages, id string) string {
	switch id {
	case "suqing":
		return m.TtsVoiceSuqing()
	case "linxi":
		return m.TtsVoiceLinxi()
	case "luchuan":
		return m.TtsVoiceLuchuan()
	default:
		return id
	}
}

func localError(m locales.Messages, err error) string {
	switch {
	case errors.Is(err, controller.ErrEmpty):
		return m.TtsErrorEmpty()
	case errors.Is(err, controller.ErrTooLong):
		return m.TtsErrorLong(strconv.Itoa(controller.MaxInputRunes))
	case errors.Is(err, controller.ErrIncomplete):
		return m.TtsErrorIncomplete()
	case errors.Is(err, controller.ErrBusy), errors.Is(err, controller.ErrClosed):
		return m.TtsErrorBusy()
	case err == nil:
		return ""
	default:
		return err.Error()
	}
}

func errorText(m locales.Messages, kind, detail string) string {
	switch kind {
	case "long":
		return m.TtsErrorAudioLong()
	case "install":
		return m.TtsErrorInstall(detail)
	case "synthesize":
		return m.TtsErrorSynthesize(detail)
	case "play":
		return m.TtsErrorPlay(detail)
	case "delete":
		return m.TtsErrorDelete(detail)
	default:
		return detail
	}
}

func formatSpeed(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func percent(downloaded, total int64) string {
	if total <= 0 {
		return "0"
	}
	n := min(max(downloaded*100/total, 0), 100)
	return strconv.FormatInt(n, 10)
}

func mb(bytes int64) string {
	return fmt.Sprintf("%.1f", float64(bytes)/(1<<20))
}

func set[T comparable](sig *ui.Signal[T], v T) {
	if sig.Peek() != v {
		sig.Set(v)
	}
}
