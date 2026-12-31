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

type dataOutcome struct {
	message string
	after   func()
}

func runDataAction(busy *ui.Signal[bool], success, failure *ui.Signal[string], failMessage func(string) string, work func(locale string) (dataOutcome, error)) {
	if busy.Peek() {
		return
	}
	success.Set("")
	failure.Set("")
	busy.Set(true)
	ctx := ui.Current()
	locale := components.CurrentLocale()
	go func() {
		outcome, err := work(locale)
		ctx.Post(func() {
			busy.Set(false)
			if err != nil {
				failure.Set(failMessage(err.Error()))
				return
			}
			if outcome.message != "" {
				success.Set(outcome.message)
			}
			if outcome.after != nil {
				outcome.after()
			}
		})
	}()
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
						if actions.Import == nil {
							return
						}
						runDataAction(busy, success, failure, m.SettingsDataImportFailed, func(locale string) (dataOutcome, error) {
							confirm, err := actions.Import(locale)
							if err != nil {
								return dataOutcome{}, err
							}
							return dataOutcome{after: confirm}, nil
						})
					},
				})
				components.Button(components.ButtonProps{
					Label:   m.SettingsDataExport(),
					Variant: components.ButtonSecondary,
					Disabled: func() bool {
						return busy.Get()
					},
					OnClick: func() {
						if actions.Export == nil {
							return
						}
						runDataAction(busy, success, failure, m.SettingsDataExportFailed, func(locale string) (dataOutcome, error) {
							path, err := actions.Export(locale)
							if err != nil {
								return dataOutcome{}, err
							}
							if path == "" {
								return dataOutcome{}, nil
							}
							return dataOutcome{message: m.SettingsDataExportSuccess(path)}, nil
						})
					},
				})
			})
		},
	})
}
