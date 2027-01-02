package icons

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const keyboardFrame = `<rect width="20" height="16" x="2" y="4" rx="2"/><path d="M7 16h10"/>`

type keyboardKey struct {
	x, y float64
}

var keyboardKeys = []keyboardKey{
	{6, 8}, {10, 8}, {14, 8}, {18, 8},
	{8, 12}, {12, 12}, {16, 12},
}

func keyboardKeyPaths() string {
	var paths []byte
	for _, key := range keyboardKeys {
		paths = fmt.Appendf(paths, `<path d="M%g %gh.01"/>`, key.x, key.y)
	}
	return string(paths)
}

var Keyboard = strokeIcon(keyboardFrame + keyboardKeyPaths())
var keyboardFrameIcon = strokeIcon(keyboardFrame)

func KeyboardIcon() *ui.SVG { return Keyboard }

var keyboardKeyParts = func() []struct {
	icon *ui.SVG
	x, y float32
} {
	parts := make([]struct {
		icon *ui.SVG
		x, y float32
	}, len(keyboardKeys))
	for i, key := range keyboardKeys {
		parts[i].icon = dotSVG(key.x, key.y)
		parts[i].x = float32(key.x)
		parts[i].y = float32(key.y)
	}
	return parts
}()

func keyboardKeyFrames(i int) []ui.Keyframe {
	delay := time.Duration(i) * 55 * time.Millisecond
	pressEnd := delay + 90*time.Millisecond
	releaseEnd := pressEnd + 110*time.Millisecond
	frames := []ui.Keyframe{{At: 0, Value: 0}}
	if delay > 0 {
		frames = append(frames, ui.Keyframe{At: delay, Value: 0})
	}
	return append(frames,
		ui.Keyframe{At: pressEnd, Value: 1, Ease: ui.EaseOut},
		ui.Keyframe{At: releaseEnd, Value: 0, Ease: ui.EaseInOut},
	)
}

func keyboardAnimated(p CustomAnimationProps) ui.Element {
	size := p.Size
	if size <= 0 {
		size = 20
	}
	motions := make([]*ui.Animated, len(keyboardKeyParts))
	for i := range motions {
		motions[i] = ui.NewAnimated(0, ui.Animation{})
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
			m.Jump(0)
			m.Play(keyboardKeyFrames(i))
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
	dot := size * 4 / 24
	press := size * 1.5 / 24
	return slot.Children(func() {
		ui.Icon(keyboardFrameIcon).Style(style.Of(
			style.Width(size),
			style.Height(size),
		))
		for i, part := range keyboardKeyParts {
			m := motions[i]
			ui.Icon(part.icon).Style(style.Of(
				style.Position(style.Absolute),
				style.Width(dot),
				style.Height(dot),
				style.Left(size*part.x/24-dot/2),
				style.Dynamic(func() style.Attr {
					return style.Top(size*part.y/24 - dot/2 + press*m.Get())
				}),
			))
		}
	})
}

func init() {
	registerCustomAnimation(Keyboard, keyboardAnimated)
}
