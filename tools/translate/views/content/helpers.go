package content

import (
	"errors"
	"fmt"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/translate/adapter"
	"my-tools/tools/translate/controller"
	"my-tools/tools/translate/locales"
)

func licenseCard(m locales.Messages, engine *ui.Signal[string], specs *[]adapter.Spec, host tool.Host) {
	ui.DynamicOn(engine.Get, func(id string) {
		var spec adapter.Spec
		for _, item := range *specs {
			if item.ID == id {
				spec = item
				break
			}
		}
		if spec.ID == "" || spec.Attribution.SourceURL == "" {
			return
		}
		components.Card(func() {
			components.Text(func() string {
				return m.TranslateAttribution(spec.Name, spec.Attribution.License)
			}, components.TextMuted)
			components.Row(components.Layout{Gap: components.SpaceSmall}, func() {
				components.Button(components.ButtonProps{
					Label:   m.TranslateSourceLink(spec.Name),
					Variant: components.ButtonSecondary,
					Icon:    components.IconByName("external_link"),
					OnClick: func() {
						if host != nil {
							_ = host.OpenExternal(spec.Attribution.SourceURL)
						}
					},
				})
				components.Button(components.ButtonProps{
					Label:   m.TranslateModelLink(),
					Variant: components.ButtonSecondary,
					Icon:    components.IconByName("external_link"),
					OnClick: func() {
						if host != nil {
							_ = host.OpenExternal(spec.Attribution.ModelURL)
						}
					},
				})
			})
		})
	})
}

func languageOptions(languages []adapter.Language) []components.SelectOption {
	out := make([]components.SelectOption, 0, len(languages))
	for _, lang := range languages {
		out = append(out, components.SelectOption{Value: lang.Code, Label: lang.Name})
	}
	return out
}

func saveOption(m locales.Messages, ctrl *controller.Controller, notice *ui.Signal[string], fn func() error) {
	if err := fn(); err != nil {
		notice.Set(translateError(m, err))
		return
	}
	notice.Set("")
}

func translateError(m locales.Messages, err error) string {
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

func issueText(m locales.Messages, kind, detail string) string {
	switch kind {
	case "install":
		return m.TranslateErrorInstall(detail)
	case "translate":
		return m.TranslateErrorTranslate(detail)
	case "delete":
		return m.TranslateErrorDelete(detail)
	default:
		return detail
	}
}

func mb(bytes int64) string { return fmt.Sprintf("%.1f", float64(bytes)/(1<<20)) }

func set[T comparable](sig *ui.Signal[T], v T) {
	if sig.Peek() != v {
		sig.Set(v)
	}
}
