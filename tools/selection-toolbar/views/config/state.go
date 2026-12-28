package config

import (
	"errors"
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
)

type itemForm struct {
	label   *ui.Signal[string]
	icon    *ui.Signal[string]
	link    *ui.Signal[string]
	enabled *ui.Signal[bool]
}

type formState struct {
	ctrl *controller.Controller

	auto            *ui.Signal[bool]
	gesture         *ui.Signal[bool]
	events          *ui.Signal[bool]
	clipboard       *ui.Signal[bool]
	shortcutEnabled *ui.Signal[bool]
	shortcut        *ui.Signal[ui.KeyShortcut]
	itemsVersion    *ui.Signal[int]
	items           []*itemForm
	previewVersion  *ui.Signal[int]
	previewValue    controller.Settings
	dirty           *ui.Signal[bool]
	saved           *ui.Signal[bool]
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
		gesture:         ui.NewSignal(draft.MouseGesture),
		events:          ui.NewSignal(draft.SelectionEvents),
		clipboard:       ui.NewSignal(draft.ListenClipboard),
		shortcutEnabled: ui.NewSignal(draft.ShortcutEnabled),
		shortcut:        ui.NewSignal(shortcut),
		items:           buildItems(draft.Items),
		itemsVersion:    ui.NewSignal(0),
		previewValue:    ctrl.Settings(),
		previewVersion:  ui.NewSignal(0),
		dirty:           ui.NewSignal(ctrl.Dirty()),
		saved:           ui.NewSignal(false),
		saveErr:         ui.NewSignal(localizedError(ctrl.SaveError())),
		shortcutErr:     ui.NewSignal(localizedShortcutError(ctrl.ShortcutError())),
	}
}

func settingsEqual(a, b controller.Settings) bool {
	if a.AutoTrigger != b.AutoTrigger || a.MouseGesture != b.MouseGesture ||
		a.SelectionEvents != b.SelectionEvents || a.ListenClipboard != b.ListenClipboard ||
		a.ShortcutEnabled != b.ShortcutEnabled || a.Shortcut != b.Shortcut ||
		len(a.Items) != len(b.Items) {
		return false
	}
	for i := range a.Items {
		if a.Items[i] != b.Items[i] {
			return false
		}
	}
	return true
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

func buildItems(items []controller.Item) []*itemForm {
	out := make([]*itemForm, 0, len(items))
	for _, item := range items {
		out = append(out, &itemForm{
			label:   ui.NewSignal(item.Label),
			icon:    ui.NewSignal(item.Icon),
			link:    ui.NewSignal(item.Link),
			enabled: ui.NewSignal(item.Enabled),
		})
	}
	return out
}

func (st *formState) rebuildItems(items []controller.Item) {
	st.items = buildItems(items)
	st.itemsVersion.Set(st.itemsVersion.Peek() + 1)
}

func (st *formState) currentItems() []controller.Item {
	out := make([]controller.Item, 0, len(st.items))
	for _, item := range st.items {
		out = append(out, controller.Item{
			Label:   item.label.Peek(),
			Icon:    item.icon.Peek(),
			Link:    item.link.Peek(),
			Enabled: item.enabled.Peek(),
		})
	}
	return out
}

func sameItems(a, b []controller.Item) bool {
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

func (st *formState) applyStatus() {
	if applied := st.ctrl.Settings(); !settingsEqual(st.previewValue, applied) {
		st.previewValue = applied
		st.previewVersion.Set(st.previewVersion.Peek() + 1)
	}
	st.dirty.Set(st.ctrl.Dirty())
	st.saveErr.Set(localizedError(st.ctrl.SaveError()))
	st.shortcutErr.Set(localizedShortcutError(st.ctrl.ShortcutError()))
}

func localizedShortcutError(raw string) string {
	if raw == "" {
		return ""
	}
	return locales.In(components.CurrentLocale()).SelectionToolbarErrorShortcutRegister(raw)
}

func (st *formState) refresh() {
	if st.disposed.Load() {
		return
	}
	draft := st.ctrl.Draft()
	if st.auto.Peek() != draft.AutoTrigger {
		st.auto.Set(draft.AutoTrigger)
	}
	if st.gesture.Peek() != draft.MouseGesture {
		st.gesture.Set(draft.MouseGesture)
	}
	if st.events.Peek() != draft.SelectionEvents {
		st.events.Set(draft.SelectionEvents)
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
	if !sameItems(st.currentItems(), draft.Items) {
		st.rebuildItems(draft.Items)
	}
	st.applyStatus()
}

func (st *formState) markEdited() {
	st.saved.Set(false)
}

func (st *formState) updateItem(index int) {
	if index < 0 || index >= len(st.items) {
		return
	}
	form := st.items[index]
	st.ctrl.UpdateItem(index, controller.Item{
		Label:   form.label.Peek(),
		Icon:    form.icon.Peek(),
		Link:    form.link.Peek(),
		Enabled: form.enabled.Peek(),
	})
	st.markEdited()
}

func (st *formState) addItem(label string) {
	st.ctrl.AddItem(controller.Item{Label: label, Icon: "", Link: "", Enabled: true})
	st.rebuildItems(st.ctrl.Draft().Items)
	st.markEdited()
}

func (st *formState) removeItem(index int) {
	st.ctrl.RemoveItem(index)
	st.rebuildItems(st.ctrl.Draft().Items)
	st.markEdited()
}

func (st *formState) moveItem(index, delta int) {
	st.ctrl.MoveItem(index, delta)
	st.rebuildItems(st.ctrl.Draft().Items)
	st.markEdited()
}

func (st *formState) save() {
	if err := st.ctrl.Save(); err == nil {
		st.saved.Set(true)
	}
	st.refresh()
}

func (st *formState) discard() {
	st.ctrl.Discard()
	st.saved.Set(false)
	st.refresh()
}

const (
	itemLabelEmpty     = "label-empty"
	itemLabelLong      = "label-long"
	itemLinkEmpty      = "link-empty"
	itemLinkLong       = "link-long"
	itemIconLong       = "icon-long"
	itemsLimit         = "items-limit"
	shortcutEmpty      = "shortcut-empty"
	templateInvalid    = "template-invalid"
	placeholderUnknown = "placeholder-unknown"
	placeholderInvalid = "placeholder-invalid"
	placeholderLoc     = "placeholder-location"
)

func localizedError(err error) string {
	if err == nil {
		return ""
	}
	m := locales.In(components.CurrentLocale())
	var fe *controller.FieldError
	if !errors.As(err, &fe) {
		return m.SelectionToolbarErrorSave(err.Error())
	}
	var msg string
	switch fe.Code {
	case shortcutEmpty:
		msg = m.SelectionToolbarErrorShortcutEmpty()
	case itemsLimit:
		msg = m.SelectionToolbarErrorItemsLimit()
	case itemLabelEmpty:
		msg = m.SelectionToolbarErrorItemLabelEmpty()
	case itemLabelLong:
		msg = m.SelectionToolbarErrorItemLabelLong()
	case itemLinkEmpty:
		msg = m.SelectionToolbarErrorItemLinkEmpty()
	case itemLinkLong:
		msg = m.SelectionToolbarErrorItemLinkLong()
	case itemIconLong:
		msg = m.SelectionToolbarErrorItemIconLong()
	case templateInvalid:
		msg = m.SelectionToolbarErrorTemplateInvalid()
	case placeholderUnknown:
		msg = m.SelectionToolbarErrorPlaceholderUnknown("{selection}")
	case placeholderInvalid:
		msg = m.SelectionToolbarErrorPlaceholderInvalid()
	case placeholderLoc:
		msg = m.SelectionToolbarErrorPlaceholderLocation("{selection}")
	default:
		msg = m.SelectionToolbarErrorSave(fe.Error())
	}
	if fe.Index >= 0 {
		msg = fmt.Sprintf("%d: %s", fe.Index+1, msg)
	}
	return msg
}

func firstRune(s string) string {
	s = strings.TrimSpace(s)
	for _, r := range s {
		return string(r)
	}
	return "?"
}
