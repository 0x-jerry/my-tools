package animatedicon

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/icons"
)

// Effect selects the animation played when the icon is hovered.
type Effect string

const (
	// Scale enlarges the icon around its center, then shrinks it back.
	Scale Effect = "scale"
	// Rotate spins the icon a full turn.
	Rotate Effect = "rotate"
	// Shake rocks the icon to one side, then the other, then straightens it.
	Shake Effect = "shake"
)

var iconEffectMap = map[*ui.SVG]Effect{
	icons.Settings: Rotate,
	icons.Info:     Shake,
}

func resolveEffect(icon *ui.SVG, effect Effect) Effect {
	if effect != "" {
		return effect
	}
	if e, ok := iconEffectMap[icon]; ok {
		return e
	}
	return Scale
}

// Props describes an animated SVG icon.
type Props struct {
	Icon  *ui.SVG
	Label string
	Size  float32
	// Effect is the hover animation; when empty it is looked up in
	// iconEffectMap, defaulting to Scale. Icons with a custom animation
	// ignore Effect.
	Effect Effect
	// Hovered reports the hover state that triggers Effect; nil uses the
	// icon's own hover.
	Hovered func() bool
}

// AnimatedIcon renders an icon whose hover effect runs as keyframes. Scale
// changes the layout size so the mask stays sharp; Rotate and Shake turn the
// icon through its pose.
func AnimatedIcon(p Props) ui.Element {
	size := p.Size
	if size <= 0 {
		size = 20
	}
	if custom, ok := icons.CustomAnimationFor(p.Icon); ok {
		return custom(icons.CustomAnimationProps{
			Size:    size,
			Label:   p.Label,
			Hovered: p.Hovered,
		})
	}
	effect := resolveEffect(p.Icon, p.Effect)
	var (
		motion *ui.Animated
		frames []ui.Keyframe
		start  float32
	)
	switch effect {
	case Rotate:
		motion = ui.NewAnimated(0, ui.Animation{})
		frames = []ui.Keyframe{
			{At: 0, Value: 0},
			{At: 420 * time.Millisecond, Value: 360, Ease: ui.EaseInOut},
		}
	case Shake:
		motion = ui.NewAnimated(0, ui.Animation{})
		frames = []ui.Keyframe{
			{At: 0, Value: 0},
			{At: 70 * time.Millisecond, Value: 15, Ease: ui.EaseOut},
			{At: 160 * time.Millisecond, Value: -15, Ease: ui.EaseInOut},
			{At: 240 * time.Millisecond, Value: 0, Ease: ui.EaseInOut},
		}
	default:
		motion = ui.NewAnimated(1, ui.Animation{})
		frames = []ui.Keyframe{
			{At: 0, Value: 1},
			{At: 100 * time.Millisecond, Value: 1.15, Ease: ui.EaseOut},
			{At: 220 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
		}
		start = 1
	}

	state := p.Hovered
	var ownHover *ui.Signal[bool]
	if state == nil {
		ownHover = ui.NewSignal(false)
		state = ownHover.Get
	}
	ui.Watch(state, func(on, prev bool) {
		if on && !prev {
			motion.Jump(start)
			motion.Play(frames)
		}
	})

	var base []style.Attr
	if effect == Scale {
		base = append(base, style.Position(style.Absolute), style.Dynamic(func() style.Attr {
			v := size * motion.Get()
			off := (size - v) / 2
			return style.Of(style.Width(v), style.Height(v), style.Left(off), style.Top(off))
		}))
	} else {
		base = append(base,
			style.Width(size),
			style.Height(size),
			style.Dynamic(func() style.Attr {
				return style.Rotate(motion.Get())
			}),
		)
	}

	slot := ui.Box().Style(style.Of(
		style.Width(size),
		style.Height(size),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.NoShrink(true),
	))
	if ownHover != nil {
		slot = slot.OnHover(ownHover.Set)
	}
	return slot.Children(func() {
		icon := ui.Icon(p.Icon).Style(style.Of(base...))
		if p.Label != "" {
			icon = icon.Label(p.Label)
		}
	})
}
