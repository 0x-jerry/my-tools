package content

import (
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/tts/controller"
	"my-tools/tools/tts/locales"
)

const (
	sourceURL = "https://github.com/kevinzhow/mili-tts"
	modelURL  = "https://huggingface.co/kevinzhow/mili-tts"
)

type signals struct {
	installed   *ui.Signal[bool]
	installing  *ui.Signal[bool]
	phase       *ui.Signal[controller.Phase]
	downloaded  *ui.Signal[int64]
	total       *ui.Signal[int64]
	errorKind   *ui.Signal[string]
	errorDetail *ui.Signal[string]
	voice       *ui.Signal[string]
	speed       *ui.Signal[string]
	input       *ui.Signal[string]
	notice      *ui.Signal[string]
	voices      []controller.VoiceOption
}

func Page(ctrl *controller.Controller, host tool.Host) func() {
	return func() {
		initial := ctrl.Snapshot()
		s := &signals{
			installed:   ui.NewSignal(initial.Installed),
			installing:  ui.NewSignal(initial.Installing),
			phase:       ui.NewSignal(initial.Phase),
			downloaded:  ui.NewSignal(initial.Progress.Downloaded),
			total:       ui.NewSignal(initial.Progress.Total),
			errorKind:   ui.NewSignal(initial.ErrorKind),
			errorDetail: ui.NewSignal(initial.Error),
			voice:       ui.NewSignal(initial.Settings.Voice),
			speed:       ui.NewSignal(formatSpeed(initial.Settings.Speed)),
			input:       ui.NewSignal(""),
			notice:      ui.NewSignal(""),
			voices:      append([]controller.VoiceOption(nil), initial.Voices...),
		}
		var disposed atomic.Bool
		c := ui.Current()
		refresh := func() {
			if disposed.Load() {
				return
			}
			st := ctrl.Snapshot()
			set(s.installed, st.Installed)
			set(s.installing, st.Installing)
			set(s.phase, st.Phase)
			set(s.downloaded, st.Progress.Downloaded)
			set(s.total, st.Progress.Total)
			set(s.errorKind, st.ErrorKind)
			set(s.errorDetail, st.Error)
			set(s.voice, st.Settings.Voice)
			set(s.speed, formatSpeed(st.Settings.Speed))
			s.voices = append(s.voices[:0], st.Voices...)
		}
		unwatch := ctrl.Watch(func() {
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
					Title:    m.TtsTitle(),
					Subtitle: m.TtsSummary(),
					Actions: func() {
						components.Button(components.ButtonProps{
							Label:   m.TtsSettingsButton(),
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
					engineCard(m, ctrl, host, s)
					synthesisCard(m, ctrl, s)
					licenseCard(m, host)
				})
			})
		})
	}
}
