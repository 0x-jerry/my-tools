package content

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
)

type itemForm struct {
	action  *ui.Signal[string]
	label   *ui.Signal[string]
	icon    *ui.Signal[string]
	enabled *ui.Signal[bool]
	config  json.RawMessage
}

type formState struct {
	ctrl    *controller.Controller
	catalog tool.ActionCatalog

	itemsVersion   *ui.Signal[int]
	items          []*itemForm
	previewVersion *ui.Signal[int]
	previewValue   controller.Settings
	showLabels     *ui.Signal[bool]
	saveErr        *ui.Signal[string]

	post     func(func())
	unwatch  func()
	disposed atomic.Bool

	editorOpen      *ui.Signal[bool]
	editorAction    *ui.Signal[string]
	editorLabel     *ui.Signal[string]
	editorIcon      *ui.Signal[string]
	editorTemplate  *ui.Signal[string]
	editingIndex    int
	editingOriginal controller.Item
}

func newState(ctrl *controller.Controller, catalog tool.ActionCatalog) *formState {
	draft := ctrl.Draft()
	return &formState{
		ctrl:            ctrl,
		catalog:         catalog,
		items:           buildItems(draft.Items),
		itemsVersion:    ui.NewSignal(0),
		previewValue:    ctrl.Settings(),
		previewVersion:  ui.NewSignal(0),
		showLabels:      ui.NewSignal(draft.ShowToolbarLabel),
		saveErr:         ui.NewSignal(localizedError(ctrl.SaveError())),
		editorOpen:      ui.NewSignal(false),
		editorAction:    ui.NewSignal(""),
		editorLabel:     ui.NewSignal(""),
		editorIcon:      ui.NewSignal(""),
		editorTemplate:  ui.NewSignal(""),
		editingIndex:    -1,
		editingOriginal: controller.Item{},
	}
}

func (st *formState) attach(post func(func())) {
	log.Printf("selection-toolbar: config form attach")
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
			action:  ui.NewSignal(item.Action),
			label:   ui.NewSignal(item.Label),
			icon:    ui.NewSignal(item.Icon),
			enabled: ui.NewSignal(item.Enabled),
			config:  append(json.RawMessage(nil), item.Config...),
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
			Action:  item.action.Peek(),
			Label:   item.label.Peek(),
			Icon:    item.icon.Peek(),
			Config:  append(json.RawMessage(nil), item.config...),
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
		if a[i].Action != b[i].Action || a[i].Label != b[i].Label || a[i].Icon != b[i].Icon || a[i].Enabled != b[i].Enabled || !bytes.Equal(a[i].Config, b[i].Config) {
			return false
		}
	}
	return true
}

func (st *formState) applyStatus() {
	if applied := st.ctrl.Settings(); !sameItems(st.previewValue.Items, applied.Items) || st.previewValue.ShowToolbarLabel != applied.ShowToolbarLabel {
		st.previewValue = applied
		st.previewVersion.Set(st.previewVersion.Peek() + 1)
	}
	st.saveErr.Set(localizedError(st.ctrl.SaveError()))
}

func (st *formState) refresh() {
	if st.disposed.Load() {
		return
	}
	draft := st.ctrl.Draft()
	if !sameItems(st.currentItems(), draft.Items) {
		st.rebuildItems(draft.Items)
	}
	if st.showLabels.Peek() != draft.ShowToolbarLabel {
		st.showLabels.Set(draft.ShowToolbarLabel)
	}
	st.applyStatus()
}

func (st *formState) updateItem(index int) {
	if index < 0 || index >= len(st.items) {
		return
	}
	form := st.items[index]
	st.ctrl.UpdateItem(index, controller.Item{
		Action:  form.action.Peek(),
		Label:   form.label.Peek(),
		Icon:    form.icon.Peek(),
		Config:  append(json.RawMessage(nil), form.config...),
		Enabled: form.enabled.Peek(),
	})
	st.persist()
}

func (st *formState) actionUsedElsewhere(action string) bool {
	for i, item := range st.items {
		if i == st.editingIndex {
			continue
		}
		if item.action.Peek() == action {
			return true
		}
	}
	return false
}

func (st *formState) openAdd() {
	st.editingIndex = -1
	st.editingOriginal = controller.Item{}
	st.editorAction.Set("")
	for _, info := range actionOptions(st.catalog) {
		if !st.actionUsedElsewhere(info.ID) {
			st.editorAction.Set(info.ID)
			break
		}
	}
	st.editorLabel.Set("")
	st.editorIcon.Set("")
	st.editorTemplate.Set("")
	st.editorOpen.Set(true)
}

func (st *formState) openEdit(index int) {
	if index < 0 || index >= len(st.items) {
		return
	}
	item := st.items[index]
	st.editingIndex = index
	st.editingOriginal = controller.Item{
		Action: item.action.Peek(), Label: item.label.Peek(), Icon: item.icon.Peek(),
		Config: append(json.RawMessage(nil), item.config...), Enabled: item.enabled.Peek(),
	}
	st.editorAction.Set(item.action.Peek())
	st.editorLabel.Set(item.label.Peek())
	st.editorIcon.Set(item.icon.Peek())
	template := ""
	if item.action.Peek() == controller.DeepLinkActionID {
		template = controller.DeepLinkTemplate(item.config)
	}
	st.editorTemplate.Set(template)
	st.editorOpen.Set(true)
}

func (st *formState) submitEditor() {
	action := st.editorAction.Peek()
	config := json.RawMessage(`{}`)
	if action == controller.DeepLinkActionID {
		config = controller.DeepLinkConfig(st.editorTemplate.Peek())
	}
	item := controller.Item{
		Action:  action,
		Label:   st.editorLabel.Peek(),
		Icon:    st.editorIcon.Peek(),
		Config:  config,
		Enabled: true,
	}
	if st.editingIndex >= 0 && st.editingIndex < len(st.items) {
		item.Enabled = st.items[st.editingIndex].enabled.Peek()
		st.ctrl.UpdateItem(st.editingIndex, item)
	} else {
		st.ctrl.AddItem(item)
	}
	st.editingIndex = -1
	st.rebuildItems(st.ctrl.Draft().Items)
	st.persist()
}

func (st *formState) removeItem(index int) {
	st.ctrl.RemoveItem(index)
	st.rebuildItems(st.ctrl.Draft().Items)
	st.persist()
}

func (st *formState) moveItem(index, delta int) {
	st.ctrl.MoveItem(index, delta)
	st.rebuildItems(st.ctrl.Draft().Items)
	st.persist()
}

func (st *formState) setShowToolbarLabel(show bool) {
	st.ctrl.SetShowToolbarLabel(show)
	st.persist()
}

func (st *formState) persist() {
	if err := st.ctrl.Save(); err != nil {
		log.Printf("selection-toolbar: config form auto-save failed: %v", err)
	}
	st.refresh()
}

const (
	itemsLimit    = "items-limit"
	shortcutEmpty = "shortcut-empty"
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
	case "action-invalid":
		msg = m.SelectionToolbarErrorActionInvalid()
	case "config-invalid", "config-unexpected":
		msg = m.SelectionToolbarErrorConfigInvalid()
	case "template-empty":
		msg = m.SelectionToolbarErrorTemplateEmpty()
	case "template-long":
		msg = m.SelectionToolbarErrorTemplateLong()
	case "template-invalid":
		msg = m.SelectionToolbarErrorTemplateInvalid()
	case "placeholder-unknown":
		msg = m.SelectionToolbarErrorPlaceholderUnknown("{selection}")
	case "placeholder-invalid":
		msg = m.SelectionToolbarErrorPlaceholderInvalid()
	case "placeholder-location":
		msg = m.SelectionToolbarErrorPlaceholderLocation("{selection}")
	case "label-long":
		msg = m.SelectionToolbarErrorItemLabelLong()
	case "icon-long":
		msg = m.SelectionToolbarErrorItemIconLong()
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
