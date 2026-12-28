package settings

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/settings"
)

type dictionaryToggle struct {
	id      string
	checked *ui.Signal[bool]
}

func newDictionaryToggles(enabled []string) []dictionaryToggle {
	ids := []string{
		appsettings.VocabDictionaryFreeDictionary,
		appsettings.VocabDictionaryHwxnet,
	}
	toggles := make([]dictionaryToggle, 0, len(ids))
	for _, id := range ids {
		toggles = append(toggles, dictionaryToggle{
			id:      id,
			checked: ui.NewSignal(containsString(enabled, id)),
		})
	}
	return toggles
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func enabledDictionaryIDs(toggles []dictionaryToggle) []string {
	ids := make([]string, 0, len(toggles))
	for _, toggle := range toggles {
		if toggle.checked.Peek() {
			ids = append(ids, toggle.id)
		}
	}
	return ids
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

func dictionaryName(id string) string {
	m := components.Messages()
	switch id {
	case appsettings.VocabDictionaryFreeDictionary:
		return m.DictFreeDictionary()
	case appsettings.VocabDictionaryHwxnet:
		return m.DictHwxnet()
	}
	return id
}

func dictionaryLanguages(id string) (string, string) {
	m := components.Messages()
	switch id {
	case appsettings.VocabDictionaryFreeDictionary:
		language := m.VocabTargetLanguageEnglish()
		return language, language
	case appsettings.VocabDictionaryHwxnet:
		language := m.VocabTargetLanguageChinese()
		return language, language
	}
	return "", ""
}

func targetLanguageRow(language *ui.Signal[string]) {
	m := components.Messages()
	components.Row(components.Layout{
		FillWidth: true,
		Gap:       components.SpaceLarge,
	}, func() {
		components.Column(components.Layout{
			Grow: true,
			Gap:  components.SpaceSmall,
		}, func() {
			components.Text(m.VocabSettingsTargetLanguageHeading(), components.TextHeading)
			components.Text(m.VocabSettingsTargetLanguageDescription(), components.TextMuted)
		})
		components.Column(components.Layout{
			Gap: components.SpaceSmall,
		}, func() {
			components.CustomSelect(components.CustomSelectProps{
				Value:    language,
				Label:    m.VocabSettingsTargetLanguageSelectLabel(),
				MinWidth: 150,
				Options: []components.SelectOption{
					{Value: string(appsettings.VocabTargetLanguageSystem), Label: m.LanguageSystem()},
					{Value: string(appsettings.VocabTargetLanguageEnglish), Label: m.VocabTargetLanguageEnglish()},
					{Value: string(appsettings.VocabTargetLanguageChinese), Label: m.VocabTargetLanguageChinese()},
				},
			})
		})
	})
}

func dictionariesRow(toggles []dictionaryToggle) {
	m := components.Messages()
	components.Column(components.Layout{
		FillWidth: true,
		Gap:       components.SpaceMedium,
	}, func() {
		components.Column(components.Layout{
			FillWidth: true,
			Gap:       components.SpaceSmall,
		}, func() {
			components.Text(m.VocabSettingsDictionariesHeading(), components.TextHeading)
			components.Text(m.VocabSettingsDictionariesDescription(), components.TextMuted)
		})
		components.Row(components.Layout{
			FillWidth: true,
			GapPX:     12,
			Wrap:      true,
		}, func() {
			for _, toggle := range toggles {
				from, to := dictionaryLanguages(toggle.id)
				components.CheckCard(components.CheckCardProps{
					Checked: toggle.checked,
					Label:   dictionaryName(toggle.id),
					DetailChildren: func() {
						components.Row(components.Layout{GapPX: 2}, func() {
							components.Text(from, components.TextMuted)
							components.SubtleIcon(components.MoveRightIcon(), 20)
							components.Text(to, components.TextMuted)
						})
					},
				})
			}
		})
	})
}
