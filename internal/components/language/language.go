package language

import (
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"my-tools/locales"
)

var selected = ui.NewSignal("")

func Set(tag string) {
	if selected.Peek() != tag {
		selected.Set(tag)
	}
}

func Selected() string {
	return selected.Get()
}

func CurrentLocale() string {
	if tag := selected.Peek(); tag != "" {
		return tag
	}
	if tag := ui.Current().Locale(); tag != "" {
		return tag
	}
	return i18n.Locale()
}

func M() locales.Messages {
	return locales.In(CurrentLocale())
}
