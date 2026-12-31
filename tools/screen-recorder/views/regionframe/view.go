package regionframe

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/screen-recorder/controller"
	"my-tools/tools/screen-recorder/locales"
	"my-tools/tools/screen-recorder/region"
)

const headerRadius = 8

func (m *model) View() {
	ui.Current().Root().Style(style.Of(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(style.Transparent),
		style.Position(style.Relative),
	)).OnPointer(m.rootPointer())
	ui.DynamicOn(components.SelectedLanguage, func(string) {
		mn := locales.In(components.CurrentLocale())
		active := func() bool { return m.state.Get().Phase.Active() }
		editing := func() bool { return !active() }
		layout := func() region.Layout { return m.state.Get().Layout }
		capture := func() region.Rect {
			l := layout()
			return region.Rect{X: l.Capture.X - l.Window.X, Y: l.Capture.Y - l.Window.Y, Width: l.Capture.Width, Height: l.Capture.Height}
		}
		outer := func() region.Rect {
			c := capture()
			return region.Rect{
				X:      c.X - region.Chrome,
				Y:      c.Y - region.Chrome,
				Width:  c.Width + 2*region.Chrome,
				Height: c.Height + 2*region.Chrome,
			}
		}
		ui.Box().Style(posStyle(capture), style.When(editing, style.Cursor(style.CursorMove)))
		border := style.Palette.Accent
		top := func() region.Rect {
			o := outer()
			return region.Rect{X: o.X, Y: o.Y, Width: o.Width, Height: region.VisualBorder}
		}
		bottom := func() region.Rect {
			o := outer()
			return region.Rect{X: o.X, Y: o.Bottom() - region.VisualBorder, Width: o.Width, Height: region.VisualBorder}
		}
		left := func() region.Rect {
			o := outer()
			return region.Rect{X: o.X, Y: o.Y, Width: region.VisualBorder, Height: o.Height}
		}
		right := func() region.Rect {
			o := outer()
			return region.Rect{X: o.Right() - region.VisualBorder, Y: o.Y, Width: region.VisualBorder, Height: o.Height}
		}
		for _, rect := range []func() region.Rect{top, bottom, left, right} {
			ui.Box().Style(posStyle(rect), style.Background(border))
		}
		handles := []region.Handle{region.HandleN, region.HandleS, region.HandleE, region.HandleW,
			region.HandleNE, region.HandleNW, region.HandleSE, region.HandleSW}
		for _, h := range handles {
			ui.Box().Style(
				posStyle(func() region.Rect { return layout().Handles[h] }),
				style.When(editing, style.Cursor(handleCursor(h))),
			)
		}
		headerAttrs := []style.Attr{
			style.Background(style.Palette.Surface),
			style.TextColor(style.Palette.Text),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.PaddingX(10),
			style.Gap(8),
			style.Align(style.Center),
		}
		header := ui.Row().Style(
			style.Of(headerAttrs...),
			posStyle(func() region.Rect { return layout().Header }),
			style.Radius(headerRadius, headerRadius, 0, 0),
			style.When(func() bool { return layout().HeaderBelow }, style.Radius(0, 0, headerRadius, headerRadius)),
			style.When(editing, style.Cursor(style.CursorGrab)),
		)
		header.Children(func() {
			ui.Show(active, func() {
				components.Button(components.ButtonProps{
					Label:    mn.ScrRegionStop(),
					Variant:  components.ButtonDanger,
					Disabled: func() bool { return m.state.Get().Phase == controller.PhaseFinalizing },
					OnClick:  func() { m.stop(mn) },
				})
			}, func() {
				components.Button(components.ButtonProps{
					Label:   mn.ScrRegionStart(),
					Variant: components.ButtonPrimary,
					OnClick: func() { m.start(mn) },
				})
			})
			components.Text(m.elapsed, components.TextStrong)
			components.Text(func() string {
				l := layout()
				return fmt.Sprintf("%d × %d", l.Capture.Width, l.Capture.Height)
			}, components.TextMuted)
			ui.Box().Style(style.Of(style.Grow(1)))
			status := func() string { return statusText(mn, m, *m.state.Get()) }
			ui.Show(func() bool { return status() != "" }, func() {
				components.TextClamped(status, 1, components.TextMuted)
			})
			components.Button(components.ButtonProps{
				Label:   mn.ScrClose(),
				Variant: components.ButtonGhost,
				OnClick: func() {
					if m.onClose != nil {
						m.onClose()
					}
				},
			})
		})
	})
}

func statusText(mn locales.Messages, m *model, v viewState) string {
	if err := m.actionErr.Get(); err != "" {
		return err
	}
	if v.ErrorKind != "" {
		return errorText(mn, v.ErrorKind, v.ErrorDetail)
	}
	switch v.Phase {
	case controller.PhaseStarting:
		return mn.ScrStatusStarting()
	case controller.PhaseRecording:
		return mn.ScrStatusRecording()
	case controller.PhaseFinalizing:
		return mn.ScrStatusFinalizing()
	}
	if v.Output != "" {
		return v.Output
	}
	return mn.ScrStatusIdle()
}

func errorText(mn locales.Messages, kind controller.ErrorKind, detail string) string {
	var text string
	switch kind {
	case controller.ErrorCapture:
		text = mn.ScrErrorCapture()
	case controller.ErrorEncoder:
		text = mn.ScrErrorEncoder()
	case controller.ErrorOutput:
		text = mn.ScrErrorOutput()
	case controller.ErrorEncode:
		text = mn.ScrErrorEncode()
	case controller.ErrorSource:
		text = mn.ScrErrorSource()
	case controller.ErrorNoFrames:
		text = mn.ScrErrorNoFrames()
	case controller.ErrorUnsupported:
		text = mn.ScrErrorUnsupported()
	default:
		text = mn.ScrErrorGeneric()
	}
	if detail != "" {
		return mn.ScrErrorDetail(strings.TrimRight(text, "。."), detail)
	}
	return text
}

func (m *model) start(mn locales.Messages) {
	m.setActionErr("")
	if m.beforeStart != nil {
		m.beforeStart()
	}
	if err := m.ctrl.Start(controller.Source{Kind: controller.SourceRegion}); err != nil {
		m.setActionErr(actionError(mn, err))
	}
}

func (m *model) stop(mn locales.Messages) {
	m.setActionErr("")
	if err := m.ctrl.Stop(); err != nil && !errors.Is(err, controller.ErrNothingToStop) {
		m.setActionErr(actionError(mn, err))
	}
}

func actionError(mn locales.Messages, err error) string {
	switch {
	case errors.Is(err, controller.ErrNotReady):
		return mn.ScrErrorNotReady()
	case errors.Is(err, controller.ErrBusy), errors.Is(err, controller.ErrRegionLocked):
		return mn.ScrErrorBusy()
	case errors.Is(err, controller.ErrRegionClosed), errors.Is(err, controller.ErrSourceMissing):
		return mn.ScrErrorSource()
	default:
		return mn.ScrErrorGeneric()
	}
}

// rootPointer stays on the persistent root so pointer capture survives the
// rebuilds that follow every move or resize.
func (m *model) rootPointer() func(ui.PointerEvent) {
	return func(ev ui.PointerEvent) {
		v := *m.state.Peek()
		if v.Phase.Active() {
			m.drag.active = false
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			h, ok := handleAt(v.Layout, ev.X, ev.Y)
			if !ok {
				return
			}
			m.dragWith(ev, h)
		default:
			if m.drag.active {
				m.dragWith(ev, m.drag.handle)
			}
		}
	}
}

func (m *model) pointer(h region.Handle) func(ui.PointerEvent) {
	return func(ev ui.PointerEvent) {
		m.dragWith(ev, h)
	}
}

func (m *model) dragWith(ev ui.PointerEvent, h region.Handle) {
	v := *m.state.Peek()
	if v.Phase.Active() {
		m.drag.active = false
		return
	}
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button != 0 {
			return
		}
		x, y := m.cursor()
		m.drag = dragState{active: true, handle: h, x: x, y: y}
	case ui.PointerMove:
		if !m.drag.active {
			return
		}
		x, y := m.cursor()
		if m.drag.handle == region.HandleNone {
			dx, dy := x-m.drag.x, y-m.drag.y
			m.drag.x, m.drag.y = x, y
			if dx == 0 && dy == 0 {
				return
			}
			_ = m.ctrl.MoveRegion(dx, dy)
		} else {
			m.drag.x, m.drag.y = x, y
			_ = m.ctrl.ResizeRegionAt(m.drag.handle, x, y)
		}
	case ui.PointerRelease, ui.PointerCancel:
		m.drag.active = false
	}
}

func handleAt(l region.Layout, x, y float32) (region.Handle, bool) {
	if inRect(l.Header, x, y) {
		return region.HandleNone, true
	}
	corners := []region.Handle{region.HandleNW, region.HandleNE, region.HandleSW, region.HandleSE}
	for _, h := range corners {
		if inRect(l.Handles[h], x, y) {
			return h, true
		}
	}
	edges := []region.Handle{region.HandleN, region.HandleS, region.HandleE, region.HandleW}
	for _, h := range edges {
		if inRect(l.Handles[h], x, y) {
			return h, true
		}
	}
	capture := region.Rect{
		X:      l.Capture.X - l.Window.X,
		Y:      l.Capture.Y - l.Window.Y,
		Width:  l.Capture.Width,
		Height: l.Capture.Height,
	}
	if inRect(capture, x, y) {
		return region.HandleNone, true
	}
	return region.HandleNone, false
}

func inRect(r region.Rect, x, y float32) bool {
	return x >= float32(r.X) && x < float32(r.Right()) && y >= float32(r.Y) && y < float32(r.Bottom())
}

func posStyle(r func() region.Rect) style.Attr {
	return style.Dynamic(func() style.Attr {
		rect := r()
		return style.Of(
			style.Position(style.Absolute),
			style.Left(rect.X),
			style.Top(rect.Y),
			style.Width(rect.Width),
			style.Height(rect.Height),
		)
	})
}

func formatElapsed(started time.Time, now time.Time) string {
	if started.IsZero() || now.Before(started) {
		return "00:00"
	}
	d := now.Sub(started).Truncate(time.Second)
	h := int(d / time.Hour)
	m := int(d%time.Hour) / int(time.Minute)
	s := int(d%time.Minute) / int(time.Second)
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

func handleCursor(h region.Handle) style.CursorShape {
	switch h {
	case region.HandleN, region.HandleS:
		return style.CursorResizeNS
	case region.HandleE, region.HandleW:
		return style.CursorResizeEW
	case region.HandleNW, region.HandleSE:
		return style.CursorResizeNWSE
	case region.HandleNE, region.HandleSW:
		return style.CursorResizeNESW
	default:
		return style.CursorMove
	}
}
