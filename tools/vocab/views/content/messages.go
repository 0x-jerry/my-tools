package content

import (
	"my-tools/internal/components"
	"my-tools/tools/vocab/locales"
)

func toolMessages() locales.Messages {
	return locales.In(components.CurrentLocale())
}
