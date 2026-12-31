package setting

import (
	"errors"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"

	"my-tools/internal/components"
)

// Process is one running application offered by the whitelist picker.
type Process struct {
	Name string
	Icon []byte
}

type formState struct {
	ctrl          *controller.Controller
	listProcesses func() []Process
	processIcons  map[string]*ui.Bitmap
	iconTried     map[string]bool

	auto             *ui.Signal[bool]
	whitelistVersion *ui.Signal[int]
	whitelist        []string
	saveErr          *ui.Signal[string]
	pickerOpen       *ui.Signal[bool]
	processQuery     *ui.Signal[string]
	processesVersion *ui.Signal[int]
	processes        []string

	post     func(func())
	unwatch  func()
	disposed atomic.Bool
}

func newState(ctrl *controller.Controller, listProcesses func() []Process) *formState {
	draft := ctrl.Draft()
	st := &formState{
		ctrl:             ctrl,
		listProcesses:    listProcesses,
		processIcons:     map[string]*ui.Bitmap{},
		iconTried:        map[string]bool{},
		auto:             ui.NewSignal(draft.AutoTrigger),
		whitelistVersion: ui.NewSignal(0),
		whitelist:        append([]string{}, draft.FallbackWhitelist...),
		saveErr:          ui.NewSignal(localizedSaveError(ctrl.SaveError())),
		pickerOpen:       ui.NewSignal(false),
		processQuery:     ui.NewSignal(""),
		processesVersion: ui.NewSignal(0),
		processes:        []string{},
	}
	st.ensureWhitelistIcons()
	return st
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
	if !sameStrings(st.whitelist, draft.FallbackWhitelist) {
		st.whitelist = append([]string{}, draft.FallbackWhitelist...)
		st.ensureWhitelistIcons()
		st.whitelistVersion.Set(st.whitelistVersion.Peek() + 1)
	}
	st.saveErr.Set(localizedSaveError(st.ctrl.SaveError()))
}

func (st *formState) saveTrigger() {
	_ = st.ctrl.Save()
	st.refresh()
}

func (st *formState) openPicker() {
	names := []string{}
	if st.listProcesses != nil {
		entries := st.listProcesses()
		st.rememberIcons(entries, nil)
		seen := map[string]bool{}
		for _, process := range entries {
			if process.Name == "" || seen[process.Name] {
				continue
			}
			seen[process.Name] = true
			names = append(names, process.Name)
		}
	}
	st.processQuery.Set("")
	st.processes = names
	st.processesVersion.Set(st.processesVersion.Peek() + 1)
	st.whitelistVersion.Set(st.whitelistVersion.Peek() + 1)
	st.pickerOpen.Set(true)
}

func (st *formState) rememberIcons(entries []Process, only map[string]bool) {
	for _, process := range entries {
		if process.Name == "" || (only != nil && !only[process.Name]) {
			continue
		}
		st.iconTried[process.Name] = true
		if st.processIcons[process.Name] != nil || len(process.Icon) == 0 {
			continue
		}
		if bitmap, err := ui.DecodeBitmapScaled(process.Icon, 32); err == nil {
			st.processIcons[process.Name] = bitmap
		}
	}
}

func (st *formState) ensureWhitelistIcons() {
	if st.listProcesses == nil {
		return
	}
	needed := map[string]bool{}
	for _, name := range st.whitelist {
		if st.processIcons[name] == nil && !st.iconTried[name] {
			needed[name] = true
		}
	}
	if len(needed) == 0 {
		return
	}
	st.rememberIcons(st.listProcesses(), needed)
	for name := range needed {
		st.iconTried[name] = true
	}
}

func (st *formState) togglePicker() {
	if st.pickerOpen.Peek() {
		st.pickerOpen.Set(false)
		return
	}
	st.openPicker()
}

func (st *formState) addProcess(name string) {
	draft := st.ctrl.Draft()
	next := append(append([]string{}, draft.FallbackWhitelist...), name)
	if len(next) > controller.MaxFallbackWhitelist {
		st.pickerOpen.Set(false)
		return
	}
	st.ctrl.SetFallbackWhitelist(next)
	st.pickerOpen.Set(false)
	st.processQuery.Set("")
	st.saveTrigger()
}

func (st *formState) removeProcess(name string) {
	draft := st.ctrl.Draft()
	next := make([]string, 0, len(draft.FallbackWhitelist))
	removed := false
	for _, entry := range draft.FallbackWhitelist {
		if !removed && entry == name {
			removed = true
			continue
		}
		next = append(next, entry)
	}
	if !removed {
		return
	}
	st.ctrl.SetFallbackWhitelist(next)
	st.saveTrigger()
}

func localizedSaveError(err error) string {
	if err == nil {
		return ""
	}
	m := locales.In(components.CurrentLocale())
	if fe, ok := errors.AsType[*controller.FieldError](err); ok {
		switch fe.Code {
		case "fallback-whitelist-limit":
			return m.SelectionToolbarErrorFallbackWhitelistLimit()
		case "fallback-whitelist-entry-long":
			return m.SelectionToolbarErrorFallbackWhitelistEntryLong()
		}
	}
	return m.SelectionToolbarErrorSave(err.Error())
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func removeProcessLabel(m locales.Messages, name string) string {
	return m.SelectionToolbarConfigRemoveApplication(name)
}

func whitelistHas(entries []string, name string) bool {
	target := strings.ToLower(strings.TrimSpace(name))
	for _, entry := range entries {
		if strings.ToLower(strings.TrimSpace(entry)) == target {
			return true
		}
	}
	return false
}
