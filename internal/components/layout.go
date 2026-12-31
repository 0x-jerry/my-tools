package components

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/chrome"
	"my-tools/internal/components/layout"
	"my-tools/internal/components/scroll_pane"
)

type Spacing = layout.Spacing
type Layout = layout.Layout

const (
	SpaceNone   = layout.SpaceNone
	SpaceSmall  = layout.SpaceSmall
	SpaceMedium = layout.SpaceMedium
	SpaceLarge  = layout.SpaceLarge
)

func Screen(children func()) ui.Element           { return layout.Screen(children) }
func Column(l Layout, children func()) ui.Element { return layout.Column(l, children) }
func Row(l Layout, children func()) ui.Element    { return layout.Row(l, children) }
func Scroll(l Layout, children func()) ui.Element { return layout.Scroll(l, children) }
func Grid(minWidth, gap float32, children func()) ui.Element {
	return layout.Grid(minWidth, gap, children)
}

type ScrollPaneProps = scroll_pane.Props

func ScrollPane(p ScrollPaneProps) ui.Element      { return scroll_pane.Pane(p) }
func Spacer() ui.Element                           { return layout.Spacer() }
func Divider() ui.Element                          { return layout.Divider() }
func TitleBar(children func()) ui.Element          { return chrome.TitleBar(children) }
func FramelessTitleBar(children func()) ui.Element { return chrome.FramelessTitleBar(children) }
func Brand(title string) ui.Element                { return chrome.Brand(title) }
func BrandMark(size float32) ui.Element            { return chrome.BrandMark(size) }
func Page(children func()) ui.Element              { return chrome.Page(children) }
func PageScroll(children func()) ui.Element        { return chrome.PageScroll(children) }
func PageHeader(p PageHeaderProps) ui.Element      { return chrome.PageHeader(p) }
func WindowSurface(children func()) ui.Element     { return chrome.WindowSurface(children) }

type PageHeaderProps = chrome.PageHeaderProps
