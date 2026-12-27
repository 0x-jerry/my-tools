package about

import (
	"time"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

// PageProps describes what the about page shows and the actions it runs.
type PageProps struct {
	Version         string
	Identifier      string
	OnCheckUpdates  func()
	OnOpenLogFolder func()
}

// Page renders the about page.
func Page(p PageProps) {
	m := components.Messages()
	version := p.Version
	if version == "" {
		version = m.DevVersion()
	}
	copied := ui.NewSignal(false)
	var resetCopy *time.Timer
	copyIdentifier := func() {
		c := ui.Current()
		c.WriteClipboardThen(p.Identifier, func(err error) {
			if err != nil {
				return
			}
			copied.Set(true)
			if resetCopy != nil {
				resetCopy.Stop()
			}
			resetCopy = time.AfterFunc(1500*time.Millisecond, func() {
				c.Post(func() { copied.Set(false) })
			})
		})
	}
	components.PageScroll(func() {
		components.PageHeader(components.PageHeaderProps{
			Title:    m.AboutTitle(),
			Subtitle: m.AboutSubtitle(),
		})
		components.Column(components.Layout{
			FillWidth: true,
			Gap:       components.SpaceMedium,
		}, func() {
			components.Card(func() {
				components.Row(components.Layout{
					Fill:     true,
					Gap:      components.SpaceMedium,
					GapPX:    14,
					AlignTop: true,
				}, func() {
					components.BrandMark(56)
					components.Column(components.Layout{
						GapPX: 5,
						Grow:  true,
					}, func() {
						components.Text("My Tools", components.TextTitle)
						components.Badge(m.VersionLabel(version), components.BadgeNeutral)
					})
					if p.Identifier != "" {
						components.Row(components.Layout{GapPX: 4}, func() {
							components.Text(p.Identifier, components.TextCaption)
							ui.DynamicOn(copied.Get, func(ok bool) {
								icon := components.CopyIcon()
								if ok {
									icon = components.CopyCheckIcon()
								}
								components.IconButton(components.IconButtonProps{
									Label:   m.CopyAppIdentifier(),
									Icon:    icon,
									Size:    26,
									OnClick: copyIdentifier,
								})
							})
						})
					}
				})
				components.Divider()
				components.Text(m.AboutDescription(), components.TextMuted)
			})
			components.Card(func() {
				components.Row(components.Layout{
					Fill:  true,
					Gap:   components.SpaceMedium,
					GapPX: 12,
				}, func() {
					components.SubtleIcon(components.RotateIcon(), 40)
					components.Column(components.Layout{GapPX: 4, Grow: true}, func() {
						components.Text(m.UpdatesHeading(), components.TextHeading)
						components.Text(m.UpdatesDescription(), components.TextMuted)
					})
					components.Button(components.ButtonProps{
						Label:   m.CheckUpdates(),
						Variant: components.ButtonPrimary,
						Icon:    components.RotateIcon(),
						OnClick: p.OnCheckUpdates,
					})
				})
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
	})
}
