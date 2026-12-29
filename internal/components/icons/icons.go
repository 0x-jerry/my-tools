package icons

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func strokeIcon(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

func IconElement(svg *ui.SVG, size float32) ui.Element {
	return ui.Icon(svg).Style(style.Of(style.Width(size), style.Height(size)))
}

func SpinningIconElement(svg *ui.SVG, size float32) ui.Element {
	turn := ui.Loop(time.Second, ui.Linear)
	return ui.Box().Style(style.Of(
		style.Width(size),
		style.Height(size),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.NoShrink(true),
	)).Children(func() {
		ui.Icon(svg).Style(style.Of(
			style.Width(size),
			style.Height(size),
			style.Dynamic(func() style.Attr { return style.Rotate(turn.Get() * 360) }),
		))
	})
}

type CustomAnimationProps struct {
	Size    float32
	Label   string
	Hovered func() bool
}

type CustomAnimation func(CustomAnimationProps) ui.Element

var customAnimations = map[*ui.SVG]CustomAnimation{}

func registerCustomAnimation(svg *ui.SVG, fn CustomAnimation) {
	customAnimations[svg] = fn
}

func CustomAnimationFor(svg *ui.SVG) (CustomAnimation, bool) {
	fn, ok := customAnimations[svg]
	return fn, ok
}
