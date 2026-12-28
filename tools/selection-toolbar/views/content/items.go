package content

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
)

func itemFieldLabel(m locales.Messages, base string, index int) string {
	return fmt.Sprintf("%s %d", base, index+1)
}

func renderItemIcon(item *itemForm) {
	ui.DynamicOn(item.icon.Get, func(name string) {
		if name != "" && components.IconExists(name) {
			components.IconBadge(components.IconByName(name), 36)
			return
		}
		components.GlyphBadge(firstRune(item.label.Peek()), 36)
	})
}

func renderItem(st *formState, m locales.Messages, index int) {
	item := st.items[index]
	components.CardSized(itemCardWidth, func() {
		components.Column(components.Layout{
			FillWidth: true,
			Gap:       components.SpaceMedium,
		}, func() {
			components.Row(components.Layout{
				FillWidth: true,
				Gap:       components.SpaceMedium,
			}, func() {
				renderItemIcon(item)
				components.Column(components.Layout{
					Grow: true,
					Gap:  components.SpaceSmall,
				}, func() {
					components.Text(func() string { return item.label.Get() }, components.TextStrong)
					components.Text(func() string { return item.description.Get() }, components.TextMuted)
				})
				components.Checkbox(components.CheckboxProps{
					Checked: item.enabled,
					Label:   itemFieldLabel(m, m.SelectionToolbarConfigItemEnabled(), index),
					OnChange: func() {
						st.updateItem(index)
					},
				})
			})
			components.Column(components.Layout{
				FillWidth: true,
				Gap:       components.SpaceSmall,
			}, func() {
				components.Text(m.SelectionToolbarConfigItemLink(), components.TextCaption)
				components.Text(func() string { return item.link.Get() }, components.TextMuted)
			})
			components.Row(components.Layout{
				FillWidth: true,
				Gap:       components.SpaceMedium,
				Between:   true,
			}, func() {
				components.Text(func() string {
					link := controller.BuildLink(item.link.Get(), "示例 text")
					return m.SelectionToolbarConfigItemExample(link)
				}, components.TextCaption)
				components.Row(components.Layout{
					Gap: components.SpaceSmall,
				}, func() {
					components.Button(components.ButtonProps{
						Label:   itemFieldLabel(m, m.SelectionToolbarConfigEditItem(), index),
						Variant: components.ButtonGhost,
						OnClick: func() { st.openEdit(index) },
					})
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
						Label:   itemFieldLabel(m, m.SelectionToolbarConfigDelete(), index),
						Icon:    components.TrashIcon(),
						OnClick: func() { st.removeItem(index) },
					})
				})
			})
		})
	})
}

const itemCardWidth = float32(560)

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
