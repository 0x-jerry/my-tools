package inputvisual

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const KeycapExitDuration = 220 * time.Millisecond

func visualTransition() *ui.Transition {
	return &ui.Transition{
		Animation:    ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut},
		Opacity:      true,
		Pose:         true,
		ExitDuration: 200 * time.Millisecond,
		ExitEase:     ui.EaseIn,
	}
}

var pressFade = ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}

var pressSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: 0.18}}

var keycapExitMotion = ui.Animation{Duration: KeycapExitDuration, Ease: ui.EaseIn, NonMotion: true}

func mousePulseFrames() []ui.Keyframe {
	return []ui.Keyframe{
		{At: 0, Value: 1},
		{At: 90 * time.Millisecond, Value: 1.07, Ease: ui.EaseOut},
		{At: 220 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
	}
}

func appearEnter() style.Attr {
	return style.Enter(style.Opacity(0), style.Scale(0.86), style.Y(4))
}

func appearExit() style.Attr {
	return style.Exit(style.Opacity(0), style.Scale(0.86), style.Y(4))
}

func keycapExit() style.Attr {
	return style.Exit(style.Opacity(0), style.Scale(0.82), style.Y(-6))
}
