package about

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	updatecontroller "my-tools/internal/controller/update"
	updateview "my-tools/internal/views/update"
)

// PageProps describes what the about page shows and the actions it runs.
type PageProps struct {
	Version         string
	Update          *updatecontroller.Controller
	OnOpenLogFolder func()
}

// Page renders the about page.
func Page(p PageProps) {
	m := components.Messages()
	version := p.Version
	if version == "" {
		version = m.DevVersion()
	}
	components.Page(func() {
		errorDetailsOpen := ui.NewSignal(p.Update != nil && p.Update.ErrorDetailsOpen())
		if p.Update != nil {
			ui.OnCleanup(p.Update.Watch(func() {
				errorDetailsOpen.Set(p.Update.ErrorDetailsOpen())
			}))
			ui.Watch(errorDetailsOpen.Get, func(open, prev bool) {
				if !open && p.Update.ErrorDetailsOpen() {
					p.Update.CloseErrorDetails()
				}
			})
		}
		components.PageHeader(components.PageHeaderProps{
			Title:    m.AboutTitle(),
			Subtitle: m.AboutSubtitle(),
		})
		components.Scroll(components.Layout{
			Gap: components.SpaceMedium,
		}, func() {
			components.Card(func() {
				components.Row(components.Layout{
					Fill:  true,
					Gap:   components.SpaceMedium,
					GapPX: 14,
				}, func() {
					components.BrandMark(56)
					components.Column(components.Layout{
						GapPX: 5,
						Grow:  true,
					}, func() {
						components.Text("My Tools", components.TextTitle)
						components.Badge(m.VersionLabel(version), components.BadgeNeutral)
					})
					components.Row(components.Layout{GapPX: 10}, func() {
						updateview.Status(p.Update)
						updateview.Control(p.Update, false)
					})
				})
				components.Divider()
				components.Text(m.AboutDescription(), components.TextMuted)
			})
			components.ExpandableCard(components.ExpandableCardProps{
				Icon:        components.CertificateIcon(),
				Title:       m.LicenseTitle(),
				Description: m.LicenseDescription(),
				ActionLabel: m.LicenseAction(),
				Lines: []string{
					"MIT License",
					"Copyright (c) 2026 Jerry",
					"Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the \"Software\"), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:",
					"The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.",
					"THE SOFTWARE IS PROVIDED \"AS IS\", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.",
				},
			})
			components.ExpandableCard(components.ExpandableCardProps{
				Icon:        components.ComponentIcon(),
				Title:       m.ThirdPartyTitle(),
				Description: m.ThirdPartyDescription(),
				ActionLabel: m.ThirdPartyAction(),
				Lines: []string{
					m.ThirdPartyMygo(),
					m.ThirdPartySqlite(),
					m.ThirdPartyXnet(),
					m.ThirdPartyMp3(),
				},
			})
			components.Card(func() {
				components.Row(components.Layout{
					Fill:  true,
					Gap:   components.SpaceMedium,
					GapPX: 12,
				}, func() {
					components.SubtleIcon(components.ScrollTextIcon(), 40)
					components.Column(components.Layout{GapPX: 4, Grow: true}, func() {
						components.Text(m.LogsTitle(), components.TextHeading)
						components.Text(m.LogsDescription(), components.TextMuted)
					})
					components.Button(components.ButtonProps{
						Label:   m.OpenLogFolder(),
						Variant: components.ButtonSecondary,
						OnClick: p.OnOpenLogFolder,
					})
				})
			})
		})
		components.ModalDialog(components.ModalDialogProps{
			Open:         errorDetailsOpen,
			Title:        func() string { return m.UpdateErrorDetailsTitle() },
			ConfirmLabel: m.ConfirmOk(),
			Width:        480,
			Children: func() {
				updateview.ErrorDetails(p.Update)
			},
		})
	})
}
