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

func M() locales.Messages {
	if tag := selected.Peek(); tag != "" {
		return locales.In(tag)
	}
	if tag := ui.Current().Locale(); tag != "" {
		return locales.In(tag)
	}
	return locales.In(i18n.Locale())
}
