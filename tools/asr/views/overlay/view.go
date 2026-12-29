package overlay

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/asr/locales"
)

// View renders the floating recognition card.
func View(state *State) {
	ui.DynamicOn(components.SelectedLanguage, func(string) {
		m := locales.In(components.CurrentLocale())
		ui.DynamicOn(state.Version().Get, func(int) {
			view := state.Snapshot()
			components.FloatingSurface(func() {
				components.Row(components.Layout{
					FillWidth: true,
					GapPX:     overlayIconGap,
				}, func() {
					overlayIcon(view.Stage)
					components.Column(components.Layout{
						Grow:  true,
						GapPX: overlayLineGap,
					}, func() {
						overlayText(m, view)
					})
				})
			})
		})
	})
}

func overlayIcon(stage Stage) ui.Element {
	switch stage {
	case StageLoading, StageTranscribing, StageInjecting:
		return components.SpinnerBadge(overlayIconSize)
	case StageRecording, StageNoSpeech:
		return components.IconBadge(components.IconByName("mic"), overlayIconSize)
	case StageResult:
		return components.IconBadge(components.IconByName("check"), overlayIconSize)
	case StageError:
		return components.IconBadge(components.IconByName("info"), overlayIconSize)
	default:
		return components.SpinnerBadge(overlayIconSize)
	}
}

func overlayText(m locales.Messages, view ViewState) {
	switch view.Stage {
	case StageRecording:
		components.Text(m.AsrContentStatusRecording(), components.TextStrong)
		if view.Text != "" {
			components.TextClamped(view.Text, overlayContentMaxLines, components.TextBody)
		}
	case StageTranscribing:
		components.Text(m.AsrContentStatusTranscribing(), components.TextStrong)
		if view.Text != "" {
			components.TextClamped(view.Text, overlayContentMaxLines, components.TextBody)
		}
	case StageInjecting:
		components.Text(m.AsrContentStatusInjecting(), components.TextStrong)
		if view.Text != "" {
			components.TextClamped(view.Text, overlayContentMaxLines, components.TextBody)
		}
	case StageResult:
		if view.Message == "target-changed" {
			components.TextClamped(m.AsrContentNoticeTargetChanged(), 1, components.TextCaption)
		}
		components.TextClamped(view.Text, overlayContentMaxLines, components.TextBody)
	case StageNoSpeech:
		components.Text(m.AsrOverlayNoSpeech(), components.TextStrong)
	case StageError:
		components.Text(m.AsrOverlayError(), components.TextStrong)
		if view.Text != "" {
			components.TextClamped(view.Text, 3, components.TextBody)
		}
		if view.Message != "" {
			components.TextClamped(m.AsrContentErrorDetail(view.Message), overlayErrorMaxLines, components.TextError)
		}
	default:
		components.Text(m.AsrContentStatusLoading(), components.TextStrong)
	}
}
