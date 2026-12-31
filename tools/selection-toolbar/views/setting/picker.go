package setting

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
)

func (st *formState) whitelistCard(m locales.Messages) {
	components.SettingRowCard(components.SettingRowCardProps{
		Title:       m.SelectionToolbarConfigFallbackWhitelist(),
		Description: m.SelectionToolbarConfigFallbackWhitelistDescription(),
		Suffix: func() {
			st.addApplicationButton(m)
		},
		Children: func() {
			components.Column(components.Layout{
				FillWidth: true,
				Gap:       components.SpaceSmall,
			}, func() {
				ui.DynamicOn(st.whitelistVersion.Get, func(int) {
					if len(st.whitelist) == 0 {
						components.Text(m.SelectionToolbarConfigFallbackWhitelistEmpty(), components.TextMuted)
					} else {
						for _, entry := range st.whitelist {
							var image *ui.Bitmap
							var icon *ui.SVG
							if bitmap := st.processIcons[entry]; bitmap != nil {
								image = bitmap
							} else {
								icon = components.IconByName("grid")
							}
							components.ListItem(components.ListItemProps{
								Title: entry,
								Image: image,
								Icon:  icon,
								Dense: true,
								Trailing: func() {
									components.IconButton(components.IconButtonProps{
										Label: removeProcessLabel(m, entry),
										Icon:  components.IconByName("x"),
										Size:  28,
										OnClick: func() {
											st.removeProcess(entry)
										},
									})
								},
							})
						}
					}
				})
				st.processPicker(m)
			})
		},
	})
}

func (st *formState) addApplicationButton(m locales.Messages) {
	atLimit := func() bool {
		st.whitelistVersion.Get()
		return len(st.whitelist) >= controller.MaxFallbackWhitelist
	}
	components.Button(components.ButtonProps{
		Label:    m.SelectionToolbarConfigAddApplication(),
		Icon:     components.PlusIcon(),
		Disabled: atLimit,
		OnClick:  st.togglePicker,
	})
}

func (st *formState) processPicker(m locales.Messages) {
	components.ModalDialog(components.ModalDialogProps{
		Open:         st.pickerOpen,
		Title:        func() string { return m.SelectionToolbarConfigSelectApplicationTitle() },
		ConfirmLabel: m.SelectionToolbarConfigClose(),
		OnConfirm:    func() {},
		Width:        440,
		Fixed: func() {
			components.TextInput(components.TextInputProps{
				Value:       st.processQuery,
				Label:       m.SelectionToolbarConfigProcessSearch(),
				Placeholder: m.SelectionToolbarConfigProcessSearchPlaceholder(),
			})
		},
		Children: func() {
			components.Column(components.Layout{
				FillWidth: true,
				Gap:       components.SpaceSmall,
			}, func() {
				ui.DynamicOnFunc(func() []string {
					query := st.processQuery.Get()
					st.whitelistVersion.Get()
					st.processesVersion.Get()
					return filterProcesses(st.processes, st.whitelist, query)
				}, func(names []string) {
					if len(names) == 0 {
						components.Text(m.SelectionToolbarConfigProcessEmpty(), components.TextMuted)
						return
					}
					for _, name := range names {
						var image *ui.Bitmap
						var icon *ui.SVG
						if bitmap := st.processIcons[name]; bitmap != nil {
							image = bitmap
						} else {
							icon = components.IconByName("grid")
						}
						components.ListItem(components.ListItemProps{
							Title: name,
							Image: image,
							Icon:  icon,
							Dense: true,
							OnClick: func() {
								st.addProcess(name)
							},
						})
					}
				}, slices.Equal)
			})
		},
	})
}

func filterProcesses(all, whitelist []string, query string) []string {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]string, 0, len(all))
	for _, name := range all {
		if whitelistHas(whitelist, name) {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(name), q) {
			continue
		}
		out = append(out, name)
	}
	return out
}
