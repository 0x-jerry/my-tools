package issues

import (
	"errors"
	"fmt"

	"my-tools/tools/translate/adapter"
	"my-tools/tools/translate/controller"
	"my-tools/tools/translate/locales"
)

func Text(m locales.Messages, kind, detail string) string {
	switch kind {
	case "install":
		return m.TranslateErrorInstall(detail)
	case "translate":
		return m.TranslateErrorTranslate(detail)
	case "delete":
		return m.TranslateErrorDelete(detail)
	case "input":
		if detail == "long" {
			return m.TranslateErrorLong(fmt.Sprint(controller.MaxInputRunes))
		}
		return m.TranslateErrorEmpty()
	default:
		return detail
	}
}

func Error(m locales.Messages, err error) string {
	switch {
	case errors.Is(err, controller.ErrEmpty):
		return m.TranslateErrorEmpty()
	case errors.Is(err, controller.ErrTooLong):
		return m.TranslateErrorLong(fmt.Sprint(controller.MaxInputRunes))
	case errors.Is(err, adapter.ErrUnsupported):
		return m.TranslateErrorUnsupported()
	case errors.Is(err, adapter.ErrIncomplete):
		return m.TranslateErrorMissing()
	case errors.Is(err, controller.ErrBusy):
		return m.TranslateErrorBusy()
	default:
		return m.TranslateErrorSave(err.Error())
	}
}
