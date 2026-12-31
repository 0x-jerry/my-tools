package translation

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/translate/adapter"
	"my-tools/tools/translate/locales"
	"my-tools/tools/translate/views/issues"
)

type Props struct {
	M           locales.Messages
	From        *ui.Signal[string]
	To          *ui.Signal[string]
	Input       *ui.Signal[string]
	Result      *ui.Signal[string]
	Missing     *ui.Signal[bool]
	Installing  *ui.Signal[bool]
	Translating *ui.Signal[bool]
	Notice      *ui.Signal[string]
	Languages   *[]adapter.Language
	Refresh     func()
	SetFrom     func() error
	SetTo       func() error
	Swap        func() error
	InputChange func()
	Clear       func()
	Translate   func() error
	Open        func()
}

func Card(p Props) ui.Element {
	m := p.M
	return components.Card(func() {
		components.Row(components.Layout{FillWidth: true, Between: true, AlignTop: true}, func() {
			components.Text(m.TranslateResultHeading(), components.TextHeading)
			components.Row(components.Layout{Gap: components.SpaceSmall, AlignTop: true}, func() {
				components.Select(components.SelectProps{
					Value:    p.From,
					MinWidth: 120,
					Label:    m.TranslateFromLabel(),
					OptionsFunc: func() []components.SelectOption {
						p.From.Get()
						p.To.Get()
						return languageOptions(*p.Languages)
					},
					OnChange: func() {
						save(p, p.SetFrom)
					},
				})
				components.Button(components.ButtonProps{
					AccessibleLabel: m.TranslateSwapButton(),
					Icon:            components.IconByName("arrow-right-left"),
					Variant:         components.ButtonGhost,
					Disabled:        func() bool { return p.Installing.Get() || p.Translating.Get() },
					OnClick:         func() { save(p, p.Swap) },
				})
				components.Select(components.SelectProps{
					Value:    p.To,
					MinWidth: 120,
					Label:    m.TranslateToLabel(),
					OptionsFunc: func() []components.SelectOption {
						p.From.Get()
						p.To.Get()
						return languageOptions(*p.Languages)
					},
					OnChange: func() {
						save(p, p.SetTo)
					},
				})
				if p.Open != nil {
					components.IconButton(components.IconButtonProps{
						Label: m.TranslateFloatingOpen(), Icon: components.IconByName("external-link"),
						OnClick: p.Open,
					})
				}
			})
		})
		components.TextArea(components.TextAreaProps{
			Value:       p.Input,
			Label:       m.TranslateInputLabel(),
			Placeholder: m.TranslateInputPlaceholder(),
			MinLines:    5,
			MaxLines:    14,
			Disabled: func() bool {
				return p.Installing.Get() || p.Translating.Get() || p.Missing.Get()
			},
			OnChange: func() {
				if p.Translating.Peek() || p.Installing.Peek() {
					return
				}
				p.InputChange()
				p.Notice.Set("")
			},
		})
		components.Row(components.Layout{FillWidth: true, AlignTop: true, Gap: components.SpaceSmall}, func() {
			components.Spacer()
			components.Button(components.ButtonProps{
				Label:    m.TranslateClearButton(),
				Variant:  components.ButtonGhost,
				Disabled: func() bool { return p.Translating.Get() || p.Input.Get() == "" },
				OnClick: func() {
					p.Input.Set("")
					p.Clear()
					p.Notice.Set("")
				},
			})
			components.Button(components.ButtonProps{
				Label:   m.TranslateButton(),
				Variant: components.ButtonPrimary,
				Disabled: func() bool {
					return p.Input.Get() == "" || p.Missing.Get() || p.Installing.Get() || p.Translating.Get()
				},
				OnClick: func() {
					if err := p.Translate(); err != nil {
						p.Notice.Set(issues.Error(m, err))
						return
					}
					p.Notice.Set("")
				},
			})
		})
		components.TextArea(components.TextAreaProps{
			Value:    p.Result,
			Label:    m.TranslateResultHeading(),
			MinLines: 5,
			MaxLines: 14,
			PlaceholderFunc: func() string {
				if p.Translating.Get() {
					return m.TranslateTranslating()
				}
				return m.TranslateResultEmpty()
			},
			ReadOnly: func() bool { return true },
		})
	})
}

func save(p Props, fn func() error) {
	if err := fn(); err != nil {
		p.Notice.Set(issues.Error(p.M, err))
	} else {
		p.Notice.Set("")
	}
	p.Refresh()
}

func languageOptions(languages []adapter.Language) []components.SelectOption {
	out := make([]components.SelectOption, 0, len(languages))
	for _, lang := range languages {
		out = append(out, components.SelectOption{Value: lang.Code, Label: lang.Name})
	}
	return out
}
