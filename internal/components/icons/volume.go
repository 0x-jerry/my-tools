package icons

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	volumeSpeakerShape = `<path d="M11 4.702a.705.705 0 0 0-1.203-.498L6.413 7.587A1.4 1.4 0 0 1 5.416 8H3a1 1 0 0 0-1 1v6a1 1 0 0 0 1 1h2.416a1.4 1.4 0 0 1 .997.413l3.383 3.384A.705.705 0 0 0 11 19.298z"/>`
	volumeWaveNear     = `<path d="M16 9a5 5 0 0 1 0 6"/>`
	volumeWaveFar      = `<path d="M19.364 18.364a9 9 0 0 0 0-12.728"/>`
)

var Volume = strokeIcon(volumeSpeakerShape + volumeWaveNear + volumeWaveFar)
var volumeSpeakerIcon = strokeIcon(volumeSpeakerShape)
var volumeWaveIcons = []*ui.SVG{
	strokeIcon(volumeWaveNear),
	strokeIcon(volumeWaveFar),
}

func VolumeIcon() *ui.SVG { return Volume }

func volumeWaveFrames(i int) []ui.Keyframe {
	delay := time.Duration(i) * 130 * time.Millisecond
	dipEnd := delay + 120*time.Millisecond
	restoreEnd := dipEnd + 140*time.Millisecond
	frames := []ui.Keyframe{{At: 0, Value: 1}}
	if delay > 0 {
		frames = append(frames, ui.Keyframe{At: delay, Value: 1})
	}
	return append(frames,
		ui.Keyframe{At: dipEnd, Value: 0.25, Ease: ui.EaseOut},
		ui.Keyframe{At: restoreEnd, Value: 1, Ease: ui.EaseInOut},
	)
}

func volumeAnimated(p CustomAnimationProps) ui.Element {
	size := p.Size
	if size <= 0 {
		size = 20
	}
	motions := make([]*ui.Animated, len(volumeWaveIcons))
	for i := range motions {
		motions[i] = ui.NewAnimated(1, ui.Animation{})
	}
	state := p.Hovered
	var ownHover *ui.Signal[bool]
	if state == nil {
		ownHover = ui.NewSignal(false)
		state = ownHover.Get
	}
	ui.Watch(state, func(on, prev bool) {
		if !on || prev {
			return
		}
		for i, m := range motions {
			m.Jump(1)
			m.Play(volumeWaveFrames(i))
		}
	})
	slot := ui.Box().Style(style.Of(
		style.Width(size),
		style.Height(size),
		style.NoShrink(true),
	))
	if p.Label != "" {
		slot = slot.Role(ui.RoleImage).Label(p.Label)
	}
	if ownHover != nil {
		slot = slot.OnHover(ownHover.Set)
	}
	return slot.Children(func() {
		ui.Icon(volumeSpeakerIcon).Style(style.Of(
			style.Width(size),
			style.Height(size),
		))
		for i, wave := range volumeWaveIcons {
			m := motions[i]
			ui.Icon(wave).Style(style.Of(
				style.Position(style.Absolute),
				style.Width(size),
				style.Height(size),
				style.Dynamic(func() style.Attr {
					return style.Opacity(m.Get())
				}),
			))
		}
	})
}

func init() {
	registerCustomAnimation(Volume, volumeAnimated)
}
