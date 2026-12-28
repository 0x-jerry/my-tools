package content

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
)

func itemFieldLabel(m locales.Messages, base string, index int) string {
	return fmt.Sprintf("%s %d", base, index+1)
}

func renderItemIcon(item *itemForm, fallbackLabel string) {
	ui.DynamicOn(item.icon.Get, func(name string) {
		if name != "" && components.IconExists(name) {
			components.Icon(components.IconByName(name), 32)
			return
		}
		label := strings.TrimSpace(item.label.Peek())
		if label == "" {
			label = fallbackLabel
		}
		components.Glyph(firstRune(label), 32)
	})
}

func renderItem(st *formState, m locales.Messages, index int) {
	item := st.items[index]
	components.Card(func() {
		components.Row(components.Layout{
			FillWidth: true,
			Gap:       components.SpaceMedium,
		}, func() {
			components.Checkbox(components.CheckboxProps{
				Checked:   item.enabled,
				Label:     itemFieldLabel(m, m.SelectionToolbarConfigItemEnabled(), index),
				HideLabel: true,
				OnChange: func() {
					st.updateItem(index)
				},
			})
			info, available := findAction(st.catalog, item.action.Get())
			label := item.label.Get()
			if available {
				label = buttonLabel(info, label)
			}
			renderItemIcon(item, label)
			description := ""
			if available {
				description = actionDescription(info)
			} else {
				description = m.SelectionToolbarConfigActionUnavailableLabel() + "：" + item.action.Get()
			}
			components.Row(components.Layout{
				Grow: true,
				Gap:  components.SpaceMedium,
			}, func() {
				components.Text(func() string { return label }, components.TextStrong)
				components.Row(components.Layout{Grow: true}, func() {
					components.Text(func() string { return description }, components.TextMuted)
				})
			})
			components.Row(components.Layout{
				Gap: components.SpaceSmall,
			}, func() {
				components.IconButton(components.IconButtonProps{
					Label:    itemFieldLabel(m, m.SelectionToolbarConfigMoveUp(), index),
					Icon:     components.ArrowUpIcon(),
					Disabled: func() bool { return index == 0 },
					OnClick:  func() { st.moveItem(index, -1) },
				})
				components.IconButton(components.IconButtonProps{
					Label:    itemFieldLabel(m, m.SelectionToolbarConfigMoveDown(), index),
					Icon:     components.ArrowDownIcon(),
					Disabled: func() bool { return index >= len(st.items)-1 },
					OnClick:  func() { st.moveItem(index, 1) },
				})
				components.IconButton(components.IconButtonProps{
					Label:   itemFieldLabel(m, m.SelectionToolbarConfigEditItem(), index),
					Icon:    components.PencilIcon(),
					OnClick: func() { st.openEdit(index) },
				})
				components.IconButton(components.IconButtonProps{
					Label:   itemFieldLabel(m, m.SelectionToolbarConfigDelete(), index),
					Icon:    components.TrashIcon(),
					OnClick: func() { st.removeItem(index) },
				})
			})
		})
	})
}

func renderAddButton(st *formState, m locales.Messages) ui.Element {
	return components.Button(components.ButtonProps{
		Label:   m.SelectionToolbarConfigAddItem(),
		Icon:    components.PlusIcon(),
		Variant: components.ButtonSecondary,
		Disabled: func() bool {
			return len(st.items) >= controller.MaxItems
		},
		OnClick: st.openAdd,
	})
}

func renderItems(st *formState, m locales.Messages) {
	components.Column(components.Layout{
		FillWidth: true,
		Gap:       components.SpaceMedium,
	}, func() {
		ui.DynamicOn(st.itemsVersion.Get, func(int) {
			if len(st.items) == 0 {
				components.Text(m.SelectionToolbarConfigEmptyItems(), components.TextMuted)
				return
			}
			for i := range st.items {
				renderItem(st, m, i)
			}
		})
	})
}
