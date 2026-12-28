package settings

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
)

func fontRow(font *ui.Signal[string]) {
	m := components.Messages()
	components.SettingRowCard(components.SettingRowCardProps{
		Title:       m.FontHeading(),
		Description: m.FontDescription(),
		Suffix: func() {
			components.Select(components.SelectProps{
				Value:     font,
				Label:     m.FontSelectLabel(),
				AutoWidth: true,
				Options:   fontOptions(font.Peek()),
			})
		},
	})
}

func fontSizeRow(fontSize *ui.Signal[string]) {
	m := components.Messages()
	components.SettingRowCard(components.SettingRowCardProps{
		Title:       m.FontSizeHeading(),
		Description: m.FontSizeDescription(),
		Suffix: func() {
			components.Select(components.SelectProps{
				Value:     fontSize,
				Label:     m.FontSizeSelectLabel(),
				AutoWidth: true,
				Options:   fontSizeOptions(),
			})
		},
	})
}

func fontOptions(current string) []components.SelectOption {
	options := []components.SelectOption{{Value: "", Label: components.Messages().FontSystemDefault()}}
	seen := map[string]bool{"": true}
	for _, family := range ui.FontFamilies() {
		if family.Name == "" || seen[family.Name] {
			continue
		}
		seen[family.Name] = true
		options = append(options, components.SelectOption{
			Value: family.Name,
			Label: family.Name,
		})
	}
	if !seen[current] {
		options = append(options, components.SelectOption{})
		copy(options[2:], options[1:])
		options[1] = components.SelectOption{
			Value: current,
			Label: current,
		}
	}
	return options
}

func fontSizeOptions() []components.SelectOption {
	options := make([]components.SelectOption, 0, appsettings.MaxFontSize-appsettings.MinFontSize+1)
	for size := appsettings.MinFontSize; size <= appsettings.MaxFontSize; size++ {
		value := strconv.Itoa(size)
		options = append(options, components.SelectOption{Value: value, Label: value})
	}
	return options
}

func languageRow(language *ui.Signal[string]) {
	m := components.Messages()
	components.SettingRowCard(components.SettingRowCardProps{
		Title:       m.LanguageHeading(),
		Description: m.LanguageDescription(),
		Suffix: func() {
			components.Select(components.SelectProps{
				Value:     language,
				Label:     m.LanguageSelectLabel(),
				AutoWidth: true,
				Options: []components.SelectOption{
					{Value: string(appsettings.LanguageSystem), Label: m.LanguageSystem()},
					{Value: string(appsettings.LanguageChinese), Label: m.LanguageChinese()},
					{Value: string(appsettings.LanguageEnglish), Label: m.LanguageEnglish()},
				},
			})
		},
	})
}
