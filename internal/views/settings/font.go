package settings

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
)

func fontRow(font *ui.Signal[string]) {
	m := components.Messages()
	components.Row(components.Layout{
		FillWidth: true,
		Gap:       components.SpaceLarge,
	}, func() {
		components.Column(components.Layout{
			Grow: true,
			Gap:  components.SpaceSmall,
		}, func() {
			components.Text(m.FontHeading(), components.TextHeading)
			components.Text(m.FontDescription(), components.TextMuted)
		})
		components.Column(components.Layout{
			Gap: components.SpaceSmall,
		}, func() {
			components.CustomSelect(components.CustomSelectProps{
				Value:    font,
				Label:    m.FontSelectLabel(),
				MinWidth: 220,
				Options:  fontOptions(font.Peek()),
			})
		})
	})
}

func fontSizeRow(fontSize *ui.Signal[string]) {
	m := components.Messages()
	components.Row(components.Layout{
		FillWidth: true,
		Gap:       components.SpaceLarge,
	}, func() {
		components.Column(components.Layout{
			Grow: true,
			Gap:  components.SpaceSmall,
		}, func() {
			components.Text(m.FontSizeHeading(), components.TextHeading)
			components.Text(m.FontSizeDescription(), components.TextMuted)
		})
		components.Column(components.Layout{
			Gap: components.SpaceSmall,
		}, func() {
			components.CustomSelect(components.CustomSelectProps{
				Value:    fontSize,
				Label:    m.FontSizeSelectLabel(),
				MinWidth: 110,
				Options:  fontSizeOptions(),
			})
		})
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
	components.Row(components.Layout{
		FillWidth: true,
		Gap:       components.SpaceLarge,
	}, func() {
		components.Column(components.Layout{
			Grow: true,
			Gap:  components.SpaceSmall,
		}, func() {
			components.Text(m.LanguageHeading(), components.TextHeading)
			components.Text(m.LanguageDescription(), components.TextMuted)
		})
		components.Column(components.Layout{
			Gap: components.SpaceSmall,
		}, func() {
			components.CustomSelect(components.CustomSelectProps{
				Value:    language,
				Label:    m.LanguageSelectLabel(),
				MinWidth: 150,
				Options: []components.SelectOption{
					{Value: string(appsettings.LanguageSystem), Label: m.LanguageSystem()},
					{Value: string(appsettings.LanguageChinese), Label: m.LanguageChinese()},
					{Value: string(appsettings.LanguageEnglish), Label: m.LanguageEnglish()},
				},
			})
		})
	})
}
