package input

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/language"
	"my-tools/internal/components/theme"
)

// SegmentedOption is one choice of a Segmented control.
type SegmentedOption struct {
	Value           string
	Label           string
	AccessibleLabel string
}

// SegmentedProps describes a segmented control bound to a string signal.
type SegmentedProps struct {
	Value   *ui.Signal[string]
	Label   string
	Options []SegmentedOption
}

func segmentedIndex(options []SegmentedOption, value string) int {
	for i, option := range options {
		if option.Value == value {
			return i
		}
	}
	return 0
}

// Segmented renders a segmented control for string choices.
func Segmented(p SegmentedProps) ui.Element {
	options := make([]SegmentedOption, len(p.Options))
	for i, option := range p.Options {
		if option.AccessibleLabel == "" {
			option.AccessibleLabel = option.Label
		}
		options[i] = option
	}
	selected := ui.NewSignal(segmentedIndex(p.Options, p.Value.Peek()))
	ui.Watch(selected.Get, func(index, _ int) {
		if index < 0 || index >= len(p.Options) {
			return
		}
		if value := p.Options[index].Value; value != p.Value.Peek() {
			p.Value.Set(value)
		}
	})
	ui.WatchFunc(p.Value.Get, func(value, _ string) {
		if want := segmentedIndex(p.Options, value); want != selected.Peek() {
			selected.Set(want)
		}
	}, nil)
	t := theme.T()
	parts := ui.SegmentedBase(selected)
	slideX := ui.NewAnimated(0, ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond}})
	slideY := ui.NewAnimated(0, ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond}})
	slideW := ui.NewAnimated(0, ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond}})
	slideH := ui.NewSignal(float32(0))
	slideShown := ui.NewSignal(false)
	var segments []ui.Element
	parts.Group.Label(p.Label).Style(style.Of(
		style.Position(style.Relative),
		style.Direction(style.Horizontal),
		style.Align(style.Stretch),
		style.Padding(2),
		style.Gap(2),
		style.Radius(t.Radius),
		style.NoShrink(true),
		style.Background(style.Palette.Background),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
	))
	parts.Group.Children(func() {
		ui.Box().Label(language.M().SegmentedSelectedBg()).AccessHidden(true).IgnoreInput(true).Style(style.Of(
			style.Position(style.Absolute),
			style.Left(0),
			style.Top(0),
			style.Background(style.Palette.Surface),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Radius(t.Radius),
			style.Dynamic(func() style.Attr {
				opacity := float32(0)
				if slideShown.Get() {
					opacity = 1
				}
				return style.Of(
					style.Width(slideW.Get()),
					style.Height(slideH.Get()),
					style.Opacity(opacity),
				)
			}),
			ui.LivePose(ui.AnimatedPose{X: slideX, Y: slideY}),
		))
		for _, option := range options {
			segment := parts.Segment().Style(style.Of(
				style.Direction(style.Horizontal),
				style.Align(style.Center),
				style.Justify(style.Center),
				style.Padding(4, 12),
				style.Radius(t.Radius-2),
				style.NoShrink(true),
				style.BorderWidth(1),
				style.BorderColor(style.Transparent),
				style.Background(style.Transparent),
				style.TextColor(style.Palette.TextMuted),
				style.Hover(style.TextColor(style.Palette.Text)),
				style.Checked(
					style.TextColor(style.Palette.Text),
					style.FontWeight(style.Medium),
				),
			)).Label(option.AccessibleLabel).Children(func() {
				ui.Text(option.Label).Style(style.Of(style.SingleLine(true)))
			})
			segments = append(segments, segment)
		}
	})
	first := true
	ui.AfterFrame(func() {
		if len(segments) == 0 {
			if slideShown.Peek() {
				slideShown.Set(false)
			}
			return
		}
		groupRect := parts.Group.LayoutBounds()
		if groupRect.W <= 0 || groupRect.H <= 0 {
			return
		}
		index := selected.Peek()
		if index < 0 || index >= len(segments) {
			if slideShown.Peek() {
				slideShown.Set(false)
			}
			return
		}
		segment := segments[index]
		if !segment.Valid() {
			return
		}
		box := segment.LayoutBounds()
		if box.W <= 0 || box.H <= 0 {
			return
		}
		x, y := box.X-groupRect.X-1, box.Y-groupRect.Y-1
		if slideH.Peek() != box.H {
			slideH.Set(box.H)
		}
		if !slideShown.Peek() {
			slideShown.Set(true)
		}
		if first {
			slideX.Jump(x)
			slideY.Jump(y)
			slideW.Jump(box.W)
			first = false
			return
		}
		if slideX.Target() != x {
			slideX.Set(x)
		}
		if slideY.Target() != y {
			slideY.Set(y)
		}
		if slideW.Target() != box.W {
			slideW.Set(box.W)
		}
	})
	return parts.Group
}
