package setting

import (
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"

	"my-tools/internal/components"
)

type formState struct {
	ctrl *controller.Controller

	auto    *ui.Signal[bool]
	saveErr *ui.Signal[string]

	post     func(func())
	unwatch  func()
	disposed atomic.Bool
}

func newState(ctrl *controller.Controller) *formState {
	draft := ctrl.Draft()
	return &formState{
		ctrl:    ctrl,
		auto:    ui.NewSignal(draft.AutoTrigger),
		saveErr: ui.NewSignal(localizedSaveError(ctrl.SaveError())),
	}
}

func (st *formState) attach(post func(func())) {
	st.post = post
	st.unwatch = st.ctrl.Subscribe(func() {
		if st.disposed.Load() {
			return
		}
		if st.post != nil {
			st.post(st.refresh)
		} else {
			st.refresh()
		}
	})
}

func (st *formState) close() {
	st.disposed.Store(true)
	if st.unwatch != nil {
		st.unwatch()
	}
}

func (st *formState) refresh() {
	if st.disposed.Load() {
		return
	}
	draft := st.ctrl.Draft()
	if st.auto.Peek() != draft.AutoTrigger {
		st.auto.Set(draft.AutoTrigger)
	}
	st.saveErr.Set(localizedSaveError(st.ctrl.SaveError()))
}

func (st *formState) saveTrigger() {
	_ = st.ctrl.Save()
	st.refresh()
}

func localizedSaveError(err error) string {
	if err == nil {
		return ""
	}
	return locales.In(components.CurrentLocale()).SelectionToolbarErrorSave(err.Error())
}
