package content

import (
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/translate/adapter"
	"my-tools/tools/translate/controller"
	"my-tools/tools/translate/locales"
	"my-tools/tools/translate/views/issues"
	"my-tools/tools/translate/views/translation"
)

func Page(ctrl *controller.Controller, host tool.Host, openFloating func(string)) func() {
	return func() {
		initial := ctrl.Snapshot()
		engine := ui.NewSignal(initial.Settings.Engine)
		from := ui.NewSignal(initial.Settings.From)
		to := ui.NewSignal(initial.Settings.To)
		missing := ui.NewSignal(len(initial.Plan.Missing) > 0)
		installing := ui.NewSignal(initial.Installing)
		translating := ui.NewSignal(initial.Translating)
		result := ui.NewSignal(initial.Result)
		issueKind := ui.NewSignal(initial.IssueKind)
		issue := ui.NewSignal(initial.Issue)
		input := ui.NewSignal("")
		notice := ui.NewSignal("")
		specs := append([]adapter.Spec(nil), initial.Specs...)
		languages := append([]adapter.Language(nil), initial.Languages...)
		downloads := newDownloadController(ctrl, host, notice)

		var disposed atomic.Bool
		c := ui.Current()
		refresh := func() {
			if disposed.Load() {
				return
			}
			st := ctrl.Snapshot()
			specs = append(specs[:0], st.Specs...)
			languages = append(languages[:0], st.Languages...)
			set(engine, st.Settings.Engine)
			set(from, st.Settings.From)
			set(to, st.Settings.To)
			set(missing, len(st.Plan.Missing) > 0)
			set(installing, st.Installing)
			set(translating, st.Translating)
			set(result, st.Result)
			set(issueKind, st.IssueKind)
			set(issue, st.Issue)
		}
		unwatch := ctrl.Watch(func() {
			if disposed.Load() {
				return
			}
			c.Post(refresh)
		})
		ui.OnCleanup(func() {
			disposed.Store(true)
			unwatch()
		})

		ui.DynamicOn(components.SelectedLanguage, func(string) {
			m := locales.In(components.CurrentLocale())
			components.Page(func() {
				components.PageHeader(components.PageHeaderProps{
					Title:    m.TranslateTitle(),
					Subtitle: m.TranslateSummary(),
					Actions: func() {
						components.Button(components.ButtonProps{
							Label:   m.TranslateSettingsButton(),
							Icon:    components.SettingsIcon(),
							Variant: components.ButtonSecondary,
							OnClick: func() {
								if host != nil {
									host.OpenSettings(controller.ToolID)
								}
							},
						})
					},
				})
				components.Scroll(components.Layout{
					FillWidth: true,
					Grow:      true,
					Gap:       components.SpaceMedium,
					PadRight:  14,
				}, func() {
					engineCard(m, ctrl, engine, notice, refresh, &specs)
					translation.Card(translation.Props{
						M: m, From: from, To: to, Input: input, Result: result,
						Missing: missing, Installing: installing, Translating: translating, Notice: notice, Languages: &languages,
						Refresh:     refresh,
						SetFrom:     func() error { return ctrl.SetFrom(from.Peek()) },
						SetTo:       func() error { return ctrl.SetTo(to.Peek()) },
						Swap:        ctrl.Swap,
						InputChange: func() { ctrl.ClearResult() },
						Clear:       func() { ctrl.ClearResult() },
						Translate:   func() error { return ctrl.Translate(input.Peek()) },
						Open: func() {
							if openFloating != nil {
								openFloating(input.Peek())
							}
						},
					})
					ui.Show(func() bool { return issue.Get() != "" }, func() {
						components.Alert(func() string {
							return issues.Text(m, issueKind.Get(), issue.Get())
						}, components.AlertError)
					})
					downloadCard(downloads, notice)
					licenseCard(m, engine, &specs, host)
				})
			})
		})
	}
}

func engineCard(m locales.Messages, ctrl *controller.Controller, engine *ui.Signal[string], notice *ui.Signal[string], refresh func(), specs *[]adapter.Spec) {
	components.SettingRowCard(components.SettingRowCardProps{
		Title:       m.TranslateEngineLabel(),
		Description: m.TranslateEngineDescription(),
		Suffix: func() {
			components.Select(components.SelectProps{
				Value: engine,
				Label: m.TranslateEngineLabel(),
				OptionsFunc: func() []components.SelectOption {
					engine.Get()
					out := make([]components.SelectOption, 0, len(*specs))
					for _, spec := range *specs {
						out = append(out, components.SelectOption{Value: spec.ID, Label: spec.Name})
					}
					return out
				},
				OnChange: func() {
					saveOption(m, ctrl, notice, func() error { return ctrl.SetEngine(engine.Peek()) })
					refresh()
				},
			})
		},
	})
}
