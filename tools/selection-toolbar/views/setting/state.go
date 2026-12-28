package setting

import (
	"errors"
	"log"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
)

type formState struct {
	ctrl *controller.Controller

	auto            *ui.Signal[bool]
	clipboard       *ui.Signal[bool]
	shortcutEnabled *ui.Signal[bool]
	shortcut        *ui.Signal[ui.KeyShortcut]
	saveErr         *ui.Signal[string]
	shortcutErr     *ui.Signal[string]

	post     func(func())
	unwatch  func()
	disposed atomic.Bool
}

func newState(ctrl *controller.Controller) *formState {
	draft := ctrl.Draft()
	shortcut, err := ui.ParseKeyShortcut(draft.Shortcut)
	if err != nil {
		shortcut = ui.KeyShortcut{}
	}
	return &formState{
		ctrl:            ctrl,
		auto:            ui.NewSignal(draft.AutoTrigger),
		clipboard:       ui.NewSignal(draft.ListenClipboard),
		shortcutEnabled: ui.NewSignal(draft.ShortcutEnabled),
		shortcut:        ui.NewSignal(shortcut),
		saveErr:         ui.NewSignal(localizedSaveError(ctrl.SaveError())),
		shortcutErr:     ui.NewSignal(localizedShortcutError(ctrl.ShortcutError())),
	}
}

func (st *formState) attach(post func(func())) {
	log.Printf("selection-toolbar: setting form attach")
	st.post = post
	st.unwatch = st.ctrl.Subscribe(func() {
		if st.disposed.Load() {
			log.Printf("selection-toolbar: setting form change ignored after dispose")
			return
		}
		log.Printf("selection-toolbar: setting form controller changed")
		if st.post != nil {
			st.post(st.refresh)
		} else {
			st.refresh()
		}
	})
}

func (st *formState) close() {
	log.Printf("selection-toolbar: setting form close")
	st.disposed.Store(true)
	if st.unwatch != nil {
		st.unwatch()
	}
	log.Printf("selection-toolbar: setting form closed")
}

func (st *formState) refresh() {
	if st.disposed.Load() {
		log.Printf("selection-toolbar: setting form refresh ignored after dispose")
		return
	}
	log.Printf("selection-toolbar: setting form refresh")
	draft := st.ctrl.Draft()
	if st.auto.Peek() != draft.AutoTrigger {
		st.auto.Set(draft.AutoTrigger)
	}
	if st.clipboard.Peek() != draft.ListenClipboard {
		st.clipboard.Set(draft.ListenClipboard)
	}
	if st.shortcutEnabled.Peek() != draft.ShortcutEnabled {
		st.shortcutEnabled.Set(draft.ShortcutEnabled)
	}
	shortcut, err := ui.ParseKeyShortcut(draft.Shortcut)
	if err != nil {
		shortcut = ui.KeyShortcut{}
	}
	if st.shortcut.Peek() != shortcut {
		st.shortcut.Set(shortcut)
	}
	st.saveErr.Set(localizedSaveError(st.ctrl.SaveError()))
	st.shortcutErr.Set(localizedShortcutError(st.ctrl.ShortcutError()))
}

func (st *formState) saveTrigger() {
	log.Printf("selection-toolbar: setting form save")
	_ = st.ctrl.Save()
	st.refresh()
}

func localizedSaveError(err error) string {
	if err == nil {
		return ""
	}
	m := locales.In(components.CurrentLocale())
	var fe *controller.FieldError
	if errors.As(err, &fe) && fe.Code == "shortcut-empty" {
		return m.SelectionToolbarErrorShortcutEmpty()
	}
	return m.SelectionToolbarErrorSave(err.Error())
}

func localizedShortcutError(raw string) string {
	if raw == "" {
		return ""
	}
	return locales.In(components.CurrentLocale()).SelectionToolbarErrorShortcutRegister(raw)
}
