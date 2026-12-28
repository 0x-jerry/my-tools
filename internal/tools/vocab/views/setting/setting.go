package setting

import (
	"encoding/json"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/settings"
	"my-tools/internal/tools/vocab/controller"
	"my-tools/internal/tools/vocab/locales"
)

func toolMessages() locales.Messages {
	return locales.In(components.CurrentLocale())
}

type dictionaryToggle struct {
	id      string
	checked *ui.Signal[bool]
}

func newDictionaryToggles(enabled []string) []dictionaryToggle {
	ids := []string{controller.DictionaryCambridge, controller.DictionaryHwxnet}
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
	m := toolMessages()
	switch id {
	case controller.DictionaryCambridge:
		return m.DictCambridge()
	case controller.DictionaryHwxnet:
		return m.DictHwxnet()
	}
	return id
}

func dictionaryLanguages(id string) (string, string) {
	m := toolMessages()
	switch id {
	case controller.DictionaryCambridge:
		return m.VocabTargetLanguageEnglish(), m.VocabTargetLanguageChinese()
	case controller.DictionaryHwxnet:
		language := m.VocabTargetLanguageChinese()
		return language, language
	}
	return "", ""
}

func targetLanguageRow(language *ui.Signal[string]) {
	m := toolMessages()
	shared := components.Messages()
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
					{Value: string(controller.TargetLanguageSystem), Label: shared.LanguageSystem()},
					{Value: string(controller.TargetLanguageEnglish), Label: m.VocabTargetLanguageEnglish()},
					{Value: string(controller.TargetLanguageChinese), Label: m.VocabTargetLanguageChinese()},
				},
			})
		})
	})
}

func dictionariesRow(toggles []dictionaryToggle) {
	m := toolMessages()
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

// Setting builds the vocabulary settings view for one controller.
func Setting(ctrl *appsettings.Controller, model controller.SettingsModel) func() {
	return func() {
		current := func() controller.Settings {
			settings, err := controller.ParseSettings(ctrl.ToolSettings("vocab"))
			if err != nil {
				return controller.DefaultSettings()
			}
			return settings
		}
		initial := current()
		targetLanguage := ui.NewSignal(string(initial.TargetLanguage))
		dictionaryToggles := newDictionaryToggles(initial.Dictionaries)
		save := func(settings controller.Settings) {
			raw, err := json.Marshal(settings)
			if err != nil {
				return
			}
			_ = ctrl.SetToolSettings("vocab", raw, model.Normalize)
		}

		unwatch := ctrl.Watch(func() {
			settings := current()
			if value := string(settings.TargetLanguage); value != targetLanguage.Peek() {
				targetLanguage.Set(value)
			}
			for _, toggle := range dictionaryToggles {
				if on := containsString(settings.Dictionaries, toggle.id); on != toggle.checked.Peek() {
					toggle.checked.Set(on)
				}
			}
		})
		ui.OnCleanup(unwatch)
		ui.Watch(targetLanguage.Get, func(value, _ string) {
			settings := current()
			if string(settings.TargetLanguage) == value {
				return
			}
			settings.TargetLanguage = controller.TargetLanguage(value)
			save(settings)
		})
		for _, toggle := range dictionaryToggles {
			toggle := toggle
			ui.Watch(toggle.checked.Get, func(value, _ bool) {
				settings := current()
				ids := enabledDictionaryIDs(dictionaryToggles)
				if sameStrings(ids, settings.Dictionaries) {
					return
				}
				settings.Dictionaries = ids
				save(settings)
			})
		}

		ui.DynamicOn(components.SelectedLanguage, func(string) {
			components.Card(func() {
				targetLanguageRow(targetLanguage)
			})
			components.Card(func() {
				dictionariesRow(dictionaryToggles)
			})
		})
	}
}
