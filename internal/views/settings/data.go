package settings

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

// DataActions exports and imports application data archives.
type DataActions struct {
	Export func(locale string) (string, error)
	Import func(locale string) (func(), error)
}

func dataCard(actions DataActions, success, failure *ui.Signal[string], busy *ui.Signal[bool]) {
	m := components.Messages()
	components.SettingRowCard(components.SettingRowCardProps{
		Title:       m.SettingsDataHeading(),
		Description: m.SettingsDataDescription(),
		Suffix: func() {
			components.Row(components.Layout{
				Gap: components.SpaceSmall,
			}, func() {
				components.Button(components.ButtonProps{
					Label:   m.SettingsDataImport(),
					Variant: components.ButtonSecondary,
					Disabled: func() bool {
						return busy.Get()
					},
					OnClick: func() {
						if actions.Import == nil || busy.Peek() {
							return
						}
						success.Set("")
						failure.Set("")
						busy.Set(true)
						ctx := ui.Current()
						locale := components.CurrentLocale()
						go func() {
							confirm, err := actions.Import(locale)
							ctx.Post(func() {
								busy.Set(false)
								if err != nil {
									failure.Set(m.SettingsDataImportFailed(err.Error()))
									return
								}
								if confirm != nil {
									confirm()
								}
							})
						}()
					},
				})
				components.Button(components.ButtonProps{
					Label:   m.SettingsDataExport(),
					Variant: components.ButtonSecondary,
					Disabled: func() bool {
						return busy.Get()
					},
					OnClick: func() {
						if actions.Export == nil || busy.Peek() {
							return
						}
						success.Set("")
						failure.Set("")
						busy.Set(true)
						ctx := ui.Current()
						locale := components.CurrentLocale()
						go func() {
							path, err := actions.Export(locale)
							ctx.Post(func() {
								busy.Set(false)
								if err != nil {
									failure.Set(m.SettingsDataExportFailed(err.Error()))
									return
								}
								if path != "" {
									success.Set(m.SettingsDataExportSuccess(path))
								}
							})
						}()
					},
				})
			})
		},
	})
}
