package window

import (
	"errors"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/translate/adapter"
	"my-tools/tools/translate/controller"
	"my-tools/tools/translate/locales"
	"my-tools/tools/translate/views/issues"
	"my-tools/tools/translate/views/translation"
)

func View(r *Runtime) {
	c := ui.Current()
	snap := r.ctrl.Snapshot()
	initial := r.ctrl.Floating()
	pin := ui.NewSignal(snap.Settings.PinFloating)
	from := ui.NewSignal(snap.Settings.From)
	to := ui.NewSignal(snap.Settings.To)
	input := ui.NewSignal(initial.Source)
	result := ui.NewSignal(initial.Result)
	phase := ui.NewSignal(initial.Phase)
	missing := ui.NewSignal(len(snap.Plan.Missing) > 0)
	installing := ui.NewSignal(snap.Installing)
	translating := ui.NewSignal(initial.Phase == controller.FloatingWaiting || initial.Phase == controller.FloatingTranslating)
	notice := ui.NewSignal("")
	issueKind := ui.NewSignal(initial.IssueKind)
	issue := ui.NewSignal(initial.Issue)
	languages := append([]adapter.Language(nil), snap.Languages...)
	lastSeq := initial.Seq
	var disposed atomic.Bool

	refresh := func() {
		if disposed.Load() {
			return
		}
		state := r.ctrl.Snapshot()
		floating := r.ctrl.Floating()
		languages = append(languages[:0], state.Languages...)
		set(from, state.Settings.From)
		set(to, state.Settings.To)
		set(missing, len(state.Plan.Missing) > 0)
		set(installing, state.Installing)
		set(translating, floating.Phase == controller.FloatingWaiting || floating.Phase == controller.FloatingTranslating)
		set(result, floating.Result)
		set(phase, floating.Phase)
		set(issueKind, floating.IssueKind)
		set(issue, floating.Issue)
		if pin.Peek() != state.Settings.PinFloating {
			pin.Set(state.Settings.PinFloating)
			r.ApplyPin()
		}
		if floating.Seq != lastSeq {
			lastSeq = floating.Seq
			if floating.Source != "" {
				set(input, floating.Source)
			}
		}
	}
	unwatch := r.ctrl.Watch(func() { c.Post(refresh) })
	ui.OnCleanup(func() {
		disposed.Store(true)
		unwatch()
	})

	ui.DynamicOn(components.SelectedLanguage, func(string) {
		m := locales.In(components.CurrentLocale())
		components.WindowSurface(func() {
			components.FramelessTitleBar(func() {
				components.IconBadge(components.IconByName("languages"), 22)
				components.Text(m.TranslateFloatingTitle(), components.TextStrong)
				components.Spacer()
				ui.DynamicOn(pin.Get, func(pinned bool) {
					label := m.TranslateFloatingPin()
					icon := components.IconByName("pin")
					if pinned {
						label = m.TranslateFloatingUnpin()
						icon = components.IconByName("pin-off")
					}
					components.IconButton(components.IconButtonProps{
						Label: label, Icon: icon,
						OnClick: func() {
							next := !pin.Peek()
							pin.Set(next)
							_ = r.ctrl.SetPinFloating(next)
							r.ApplyPin()
						},
					})
				})
				components.IconButton(components.IconButtonProps{
					Label: m.TranslateFloatingOpenMain(), Icon: components.IconByName("open-in-window"),
					OnClick: func() { r.OpenMain() },
				})
				components.IconButton(components.IconButtonProps{
					Label: m.TranslateFloatingClose(), Icon: components.IconByName("x"),
					OnClick: func() { r.Close() },
				})
			})
			components.Divider()
			components.Scroll(components.Layout{
				FillWidth: true, Gap: components.SpaceMedium, Padding: components.SpaceMedium,
			}, func() {
				ui.Show(missing.Get, func() {
					components.Alert(m.TranslateErrorMissing(), components.AlertError)
				})
				ui.Show(func() bool { return phase.Get() == controller.FloatingWaiting }, func() {
					components.Text(m.TranslateFloatingWaiting(), components.TextMuted)
				})
				translation.Card(translation.Props{
					M: m, From: from, To: to, Input: input, Result: result,
					Missing: missing, Installing: installing, Translating: translating, Notice: notice, Languages: &languages,
					Refresh:     refresh,
					SetFrom:     func() error { return r.ctrl.SetFrom(from.Peek()) },
					SetTo:       func() error { return r.ctrl.SetTo(to.Peek()) },
					Swap:        r.ctrl.Swap,
					InputChange: func() { r.ctrl.ClearFloating() },
					Clear:       func() { r.ctrl.ClearFloating() },
					Translate: func() error {
						err := r.ctrl.TranslateFloating(input.Peek())
						if errors.Is(err, controller.ErrTooLong) {
							return nil
						}
						return err
					},
				})
				ui.Show(func() bool { return issue.Get() != "" }, func() {
					components.Alert(func() string {
						return issues.Text(m, issueKind.Get(), issue.Get())
					}, components.AlertError)
				})
				ui.Show(func() bool { return notice.Get() != "" }, func() {
					components.Alert(func() string { return notice.Get() }, components.AlertError)
				})
			})
		})
	})
}

func set[T comparable](sig *ui.Signal[T], value T) {
	if sig.Peek() != value {
		sig.Set(value)
	}
}
