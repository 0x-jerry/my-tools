package tray

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	updatecontroller "my-tools/internal/controller/update"
	"my-tools/internal/tool"
	updateview "my-tools/internal/views/update"
)

// Section is one tool-owned panel in the tray flyout.
type Section struct {
	ID   string
	View func()
}

// Actions are the tray view actions wired by the shell.
type Actions struct {
	OnOpenApp         func()
	OnQuit            func()
	OnViewUpdateError func()
	Sections          []Section
	Update            *updatecontroller.Controller
}

// View renders the tray window shell around tool-provided sections.
func View(p Actions) func() {
	return func() {
		m := components.Messages()
		version := mygo.App.Version()
		if version == "" {
			version = m.DevVersion()
		} else {
			version = m.VersionLabel(version)
		}
		components.Install(ui.Current())
		components.FlyoutSurface(func() {
			components.Row(components.Layout{
				FillWidth: true,
				Between:   true,
				GapPX:     8,
			}, func() {
				components.Brand("My Tools")
				components.Button(components.ButtonProps{
					Label:   m.TrayOpenApp(),
					Variant: components.ButtonGhost,
					OnClick: p.OnOpenApp,
				})
			})
			for _, section := range p.Sections {
				if section.View != nil {
					section.View()
				}
			}
			components.Row(components.Layout{
				FillWidth: true,
				GapPX:     4,
			}, func() {
				components.Text(version, components.TextMuted)
				components.Row(components.Layout{GapPX: 8}, func() {
					updateview.Status(p.Update, p.OnViewUpdateError)
					updateview.Control(p.Update, true)
				})
				components.Spacer()
				components.Button(components.ButtonProps{
					Label:   m.TrayQuit(),
					Variant: components.ButtonGhost,
					OnClick: p.OnQuit,
				})
			})
		})
	}
}

// Sections collects the enabled tools' tray panels.
func Sections(defs []tool.Definition, host tool.Host) []Section {
	var sections []Section
	for _, def := range defs {
		if def.TrayView == nil {
			continue
		}
		sections = append(sections, Section{ID: def.ID, View: def.TrayView(host)})
	}
	return sections
}

// FlyoutOptions builds the tray flyout window and its content view.
func FlyoutOptions(t *mygo.Tray, actions Actions) mygo.FlyoutOptions {
	height := 220
	if len(actions.Sections) > 1 {
		height += (len(actions.Sections) - 1) * 100
	}
	return mygo.FlyoutOptions{
		Tray:      t,
		Placement: mygo.PlacementBottom,
		Gap:       4,
		Width:     320,
		Height:    height,
		Focusable: true,
		Shadow:    true,
		Content:   ui.View(View(actions)),
	}
}
