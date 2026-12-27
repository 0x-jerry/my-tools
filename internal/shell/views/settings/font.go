package settings

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/settings"
)

func fontRow(font *ui.Signal[string]) {
	components.Row(components.Layout{
		FillWidth: true,
		Gap:       components.SpaceLarge,
	}, func() {
		components.Column(components.Layout{
			Grow: true,
			Gap:  components.SpaceSmall,
		}, func() {
			components.Text("字体", components.TextHeading)
			components.Text("选择界面文字使用的字体，修改后立即应用并保存。", components.TextMuted)
		})
		components.Column(components.Layout{
			Gap: components.SpaceSmall,
		}, func() {
			components.CustomSelect(components.CustomSelectProps{
				Value:    font,
				Label:    "字体选择",
				MinWidth: 220,
				Options:  fontOptions(font.Peek()),
			})
		})
	})
}

func fontSizeRow(fontSize *ui.Signal[string]) {
	components.Row(components.Layout{
		FillWidth: true,
		Gap:       components.SpaceLarge,
	}, func() {
		components.Column(components.Layout{
			Grow: true,
			Gap:  components.SpaceSmall,
		}, func() {
			components.Text("字体大小", components.TextHeading)
			components.Text("调整界面文字大小（像素），修改后立即应用并保存。", components.TextMuted)
		})
		components.Column(components.Layout{
			Gap: components.SpaceSmall,
		}, func() {
			components.CustomSelect(components.CustomSelectProps{
				Value:    fontSize,
				Label:    "字体大小选择",
				MinWidth: 110,
				Options:  fontSizeOptions(),
			})
		})
	})
}

func fontOptions(current string) []components.SelectOption {
	options := []components.SelectOption{{Value: "", Label: "系统默认"}}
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
