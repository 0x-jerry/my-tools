package views

import (
	"strings"

	"my-tools/tools/asr/adapter"
	"my-tools/tools/asr/adapter/tinyasr/locales"
)

type UI struct{}

func New() adapter.UI { return UI{} }

func (UI) LanguageName(locale, code string) string {
	tag := "zh-Hans"
	if strings.HasPrefix(locale, "en") {
		tag = "en"
	}
	m := locales.In(tag)
	switch code {
	case "zh":
		return m.LanguageZh()
	case "en":
		return m.LanguageEn()
	default:
		return code
	}
}
