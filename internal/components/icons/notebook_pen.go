package icons

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const notebookPenPageShape = `<path d="M13.4 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-7.4"/><path d="M2 6h4"/><path d="M2 10h4"/><path d="M2 14h4"/><path d="M2 18h4"/>`
const notebookPenPenShape = `<path d="M21.378 5.626a1 1 0 1 0-3.004-3.004l-5.01 5.012a2 2 0 0 0-.506.854l-.837 2.87a.5.5 0 0 0 .62.62l2.87-.837a2 2 0 0 0 .854-.506z"/>`

var NotebookPen = strokeIcon(notebookPenPageShape + notebookPenPenShape)
var notebookPenPage = strokeIcon(notebookPenPageShape)
var notebookPenPen = strokeIcon(notebookPenPenShape)

func NotebookPenIcon() *ui.SVG { return NotebookPen }

type notebookPenMove struct {
	at   time.Duration
	x, y float32
}

var notebookPenMoves = []notebookPenMove{
	{0, 0, 0},
	{200 * time.Millisecond, -5, 2},
	{380 * time.Millisecond, -1, 4},
	{560 * time.Millisecond, -5, 6},
	{740 * time.Millisecond, 0, 6},
	{1000 * time.Millisecond, 0, 0},
}

func notebookPenFrames() ([]ui.Keyframe, []ui.Keyframe) {
	x := make([]ui.Keyframe, len(notebookPenMoves))
	y := make([]ui.Keyframe, len(notebookPenMoves))
	for i, move := range notebookPenMoves {
		x[i] = ui.Keyframe{At: move.at, Value: move.x}
		y[i] = ui.Keyframe{At: move.at, Value: move.y}
		if i > 0 {
			x[i].Ease = ui.EaseInOut
			y[i].Ease = ui.EaseInOut
		}
	}
	return x, y
}

func notebookPenAnimated(p CustomAnimationProps) ui.Element {
	size := p.Size
	if size <= 0 {
		size = 20
	}
	xMotion := ui.NewAnimated(0, ui.Animation{})
	yMotion := ui.NewAnimated(0, ui.Animation{})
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
		xFrames, yFrames := notebookPenFrames()
		xMotion.Jump(0)
		yMotion.Jump(0)
		xMotion.Play(xFrames)
		yMotion.Play(yFrames)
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
		ui.Icon(notebookPenPage).Style(style.Of(
			style.Width(size),
			style.Height(size),
		))
		ui.Icon(notebookPenPen).Style(style.Of(
			style.Position(style.Absolute),
			style.Left(0),
			style.Top(0),
			style.Width(size),
			style.Height(size),
			style.Dynamic(func() style.Attr {
				unit := size / 24
				return style.Pose(style.Transform{
					X: xMotion.Get() * unit,
					Y: yMotion.Get() * unit,
				})
			}),
		))
	})
}

func init() {
	registerCustomAnimation(NotebookPen, notebookPenAnimated)
}
