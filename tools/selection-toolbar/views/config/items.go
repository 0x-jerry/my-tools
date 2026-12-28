package config

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
)

func iconOptions(m locales.Messages) []components.SelectOption {
	options := []components.SelectOption{{Value: "", Label: m.SelectionToolbarConfigIconDefault()}}
	for _, name := range components.IconNames() {
		options = append(options, components.SelectOption{Value: name, Label: name})
	}
	return options
}

func itemFieldLabel(m locales.Messages, base string, index int) string {
	return fmt.Sprintf("%s %d", base, index+1)
}

func renderItem(st *formState, m locales.Messages, index int) {
	item := st.items[index]
	options := iconOptions(m)
	components.Card(func() {
		components.Column(components.Layout{
			FillWidth: true,
			Gap:       components.SpaceMedium,
		}, func() {
			components.Row(components.Layout{
				FillWidth: true,
				Gap:       components.SpaceLarge,
				Stretch:   true,
			}, func() {
				components.Column(components.Layout{
					Grow: true,
					Gap:  components.SpaceSmall,
				}, func() {
					components.Field(components.FieldProps{
						Label: itemFieldLabel(m, m.SelectionToolbarConfigItemLabel(), index),
						Children: func() {
							components.TextInput(components.TextInputProps{
								Value: item.label,
								Label: itemFieldLabel(m, m.SelectionToolbarConfigItemLabelInput(), index),
								OnChange: func() {
									st.updateItem(index)
								},
							})
						},
					})
				})
				components.Column(components.Layout{
					Gap: components.SpaceSmall,
				}, func() {
					components.Field(components.FieldProps{
						Label: itemFieldLabel(m, m.SelectionToolbarConfigItemIcon(), index),
						Children: func() {
							components.Select(components.SelectProps{
								Value:    item.icon,
								Label:    itemFieldLabel(m, m.SelectionToolbarConfigItemIconSelect(), index),
								MinWidth: 160,
								Options:  options,
								OnChange: func() {
									st.updateItem(index)
								},
							})
						},
					})
				})
			})
			components.Field(components.FieldProps{
				Label: itemFieldLabel(m, m.SelectionToolbarConfigItemLink(), index),
				Children: func() {
					components.TextInput(components.TextInputProps{
						Value:       item.link,
						Label:       itemFieldLabel(m, m.SelectionToolbarConfigItemLinkInput(), index),
						Placeholder: m.SelectionToolbarConfigLinkPlaceholder("{selection}"),
						OnChange: func() {
							st.updateItem(index)
						},
					})
				},
			})
			components.Row(components.Layout{
				FillWidth: true,
				Gap:       components.SpaceMedium,
				Between:   true,
			}, func() {
				components.Checkbox(components.CheckboxProps{
					Checked: item.enabled,
					Label:   itemFieldLabel(m, m.SelectionToolbarConfigItemEnabled(), index),
					OnChange: func() {
						st.updateItem(index)
					},
				})
				components.Row(components.Layout{
					Gap: components.SpaceSmall,
				}, func() {
					components.Button(components.ButtonProps{
						Label:   itemFieldLabel(m, m.SelectionToolbarConfigInsertSelection("{selection}"), index),
						Variant: components.ButtonGhost,
						OnClick: func() {
							value := item.link.Peek()
							if strings.Contains(value, "{selection}") {
								return
							}
							item.link.Set(value + "{selection}")
							st.updateItem(index)
						},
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
			components.Text(func() string {
				link := controller.BuildLink(item.link.Get(), "示例 text")
				return m.SelectionToolbarConfigItemExample(link)
			}, components.TextCaption)
		})
	})
}

func renderItems(st *formState, m locales.Messages) {
	components.Card(func() {
		components.Column(components.Layout{
			FillWidth: true,
			Gap:       components.SpaceMedium,
		}, func() {
			components.Row(components.Layout{
				FillWidth: true,
				Gap:       components.SpaceLarge,
				Between:   true,
			}, func() {
				components.Column(components.Layout{
					Grow: true,
					Gap:  components.SpaceSmall,
				}, func() {
					components.Text(m.SelectionToolbarConfigItems(), components.TextHeading)
					components.Text(m.SelectionToolbarConfigItemsDescription("{selection}"), components.TextMuted)
				})
				components.Button(components.ButtonProps{
					Label:   m.SelectionToolbarConfigAddItem(),
					Icon:    components.PlusIcon(),
					Variant: components.ButtonSecondary,
					Disabled: func() bool {
						return len(st.items) >= controller.MaxItems
					},
					OnClick: func() { st.addItem(m.SelectionToolbarConfigNewItem()) },
				})
			})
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
	})
}
