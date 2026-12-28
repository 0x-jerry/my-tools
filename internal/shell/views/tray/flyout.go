package tray

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	vocabtray "my-tools/internal/tools/vocab/views/tray"
)

// Actions are the tray view actions wired by the shell.
type Actions struct {
	OnOpenApp func()
	OnAdd     func(string)
	OnQuit    func()
}

// View renders the tray window shell around the quick-add form.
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
			vocabtray.View(vocabtray.Props{OnAdd: p.OnAdd})()
			components.Spacer()
			components.Row(components.Layout{
				FillWidth: true,
				Between:   true,
			}, func() {
				components.Text(version, components.TextMuted)
				components.Button(components.ButtonProps{
					Label:   m.TrayQuit(),
					Variant: components.ButtonGhost,
					OnClick: p.OnQuit,
				})
			})
		})
	}
}

// FlyoutOptions builds the tray flyout window and its content view.
func FlyoutOptions(t *mygo.Tray, actions Actions) mygo.FlyoutOptions {
	return mygo.FlyoutOptions{
		Tray:      t,
		Placement: mygo.PlacementBottom,
		Gap:       4,
		Width:     320,
		Height:    220,
		Focusable: true,
		Shadow:    true,
		Content:   ui.View(View(actions)),
	}
}
